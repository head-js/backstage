package server

import (
	"bytes"
	"fmt"
	"net"
	"sort"
	"strconv"
)

type ConnectionInfo struct {
	BaseURL           string
	UnavailableReason string
}

type networkInterface struct {
	name      string
	flags     net.Flags
	addresses []net.IP
}

type interfaceLister func() ([]networkInterface, error)

func systemInterfaces() ([]networkInterface, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	result := make([]networkInterface, 0, len(interfaces))
	for _, iface := range interfaces {
		addresses, err := iface.Addrs()
		if err != nil {
			return nil, fmt.Errorf("list addresses for %s: %w", iface.Name, err)
		}
		item := networkInterface{name: iface.Name, flags: iface.Flags}
		for _, address := range addresses {
			var ip net.IP
			switch value := address.(type) {
			case *net.IPNet:
				ip = value.IP
			case *net.IPAddr:
				ip = value.IP
			default:
				ip, _, err = net.ParseCIDR(address.String())
				if err != nil {
					continue
				}
			}
			item.addresses = append(item.addresses, ip)
		}
		result = append(result, item)
	}
	return result, nil
}

func activeIPv4s(listInterfaces interfaceLister) ([]net.IP, error) {
	interfaces, err := listInterfaces()
	if err != nil {
		return nil, err
	}
	var addresses []net.IP
	seen := make(map[string]struct{})
	for _, iface := range interfaces {
		if iface.flags&net.FlagUp == 0 || iface.flags&net.FlagLoopback != 0 {
			continue
		}
		for _, address := range iface.addresses {
			ip := address.To4()
			if ip == nil || ip.IsUnspecified() || ip.IsLoopback() || ip.IsMulticast() || ip.IsLinkLocalUnicast() {
				continue
			}
			key := ip.String()
			if _, exists := seen[key]; exists {
				continue
			}
			seen[key] = struct{}{}
			addresses = append(addresses, append(net.IP(nil), ip...))
		}
	}
	sort.Slice(addresses, func(i, j int) bool {
		if addresses[i].IsPrivate() != addresses[j].IsPrivate() {
			return addresses[i].IsPrivate()
		}
		return bytes.Compare(addresses[i], addresses[j]) < 0
	})
	return addresses, nil
}

func connectionInfo(host string, port int, listInterfaces interfaceLister) ConnectionInfo {
	hostIP := net.ParseIP(host)
	if hostIP == nil {
		return ConnectionInfo{UnavailableReason: "监听主机不是 IP 地址，无法确定局域网连接地址"}
	}
	if hostIP.IsLoopback() {
		return ConnectionInfo{UnavailableReason: "服务仅监听本机地址，无法生成局域网二维码"}
	}
	if !hostIP.IsUnspecified() && hostIP.To4() == nil {
		return ConnectionInfo{UnavailableReason: "服务未监听可用于二维码的 IPv4 地址"}
	}

	addresses, err := activeIPv4s(listInterfaces)
	if err != nil {
		return ConnectionInfo{UnavailableReason: fmt.Sprintf("读取本机网卡失败：%v", err)}
	}
	if len(addresses) == 0 {
		return ConnectionInfo{UnavailableReason: "未找到可用于局域网连接的活动 IPv4 地址"}
	}

	selected := addresses[0]
	if !hostIP.IsUnspecified() {
		found := false
		for _, address := range addresses {
			if hostIP.Equal(address) {
				selected = address
				found = true
				break
			}
		}
		if !found {
			return ConnectionInfo{UnavailableReason: "服务实际监听地址不属于当前活动网卡"}
		}
	}
	return ConnectionInfo{BaseURL: "http://" + net.JoinHostPort(selected.String(), strconv.Itoa(port))}
}
