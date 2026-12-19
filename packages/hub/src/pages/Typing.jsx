import { useEffect, useMemo, useState } from "react";
import { Events } from "@wailsio/runtime";
import { QRCodeSVG } from "qrcode.react";
import { GetStatus } from "../bindings/backstage.lisitede.com/hub/hubservice.js";

function Typing() {
  const [messages, setMessages] = useState([]);
  const [baseUrl, setBaseUrl] = useState("");

  const qrValue = useMemo(
    () => baseUrl
      ? JSON.stringify({ type: "Backstage Hub Typing", version: 1, baseUrl })
      : "",
    [baseUrl],
  );

  useEffect(() => Events.On("typing:text-received", (event) => {
    if (typeof event.data === "string") {
      setMessages((current) => [...current, event.data]);
    }
  }), []);

  useEffect(() => {
    let active = true;

    const refresh = () => {
      GetStatus().then((status) => {
        if (active) setBaseUrl(status.baseUrl);
      });
    };

    refresh();
    const timer = setInterval(refresh, 3000);
    window.addEventListener("focus", refresh);
    return () => {
      active = false;
      clearInterval(timer);
      window.removeEventListener("focus", refresh);
    };
  }, []);

  return (
    <section className="flex h-full min-h-0 flex-col p-5">
      <header className="mb-4 shrink-0">
        <h1 className="text-2xl font-semibold">Typing</h1>
      </header>
      <div className="grid min-h-0 flex-1 grid-cols-[minmax(0,1fr)_260px] gap-5">
        <article className="flex min-h-0 min-w-0 flex-col rounded-box border border-base-300 bg-base-100">
          <h2 className="shrink-0 border-b border-base-300 px-4 py-3 text-sm font-medium">
            收到的文字
          </h2>
          <div className="min-h-0 flex-1 overflow-y-auto p-4">
            {messages.length === 0 ? (
              <p className="text-sm text-base-content/50">等待小程序发送文字</p>
            ) : (
              <div className="space-y-3">
                {messages.map((message, index) => (
                  <div key={index} className="rounded-lg bg-base-200 px-3 py-2">
                    <div className="typing-received-text text-sm leading-6">{message}</div>
                  </div>
                ))}
              </div>
            )}
          </div>
        </article>
        <aside className="flex min-h-0 flex-col items-center overflow-y-auto rounded-box border border-base-300 bg-base-100 p-4 text-center">
          <h2 className="mb-4 shrink-0 text-sm font-medium">手机连接</h2>
          {baseUrl ? (
            <div className="shrink-0 rounded-lg bg-white p-2">
              <QRCodeSVG
                value={qrValue}
                size={200}
                bgColor="#ffffff"
                fgColor="#000000"
                level="M"
                marginSize={4}
                title="Hub 局域网连接二维码"
              />
            </div>
          ) : (
            <div className="flex h-[216px] w-[216px] shrink-0 items-center justify-center rounded-lg border border-dashed border-base-300 px-4 text-sm text-base-content/50">
              正在读取连接地址
            </div>
          )}
          {baseUrl && (
            <code className="mt-4 break-all text-xs leading-5 text-base-content">{baseUrl}</code>
          )}
          <p className="mt-3 text-xs leading-5 text-base-content/60">
            手机需与 Hub 处于同一局域网，并允许访问该端口。
          </p>
          <p className="mt-2 text-xs leading-5 text-base-content/50">
            扫码仅检测连接，在小程序中手动发送后文字才会显示。
          </p>
        </aside>
      </div>
    </section>
  );
}

export default Typing;
