import { useCallback, useEffect, useState } from "react";
import { AddSecret, ListRecords, RemoveKey } from "../bindings/backstage.lisitede.com/hub/vaultservice.js";

function formatTime(ts) {
  const d = new Date(ts);
  if (Number.isNaN(d.getTime())) return String(ts);
  const p = (n, w = 2) => String(n).padStart(w, "0");
  return (
    `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ` +
    `${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}.${p(d.getMilliseconds(), 3)}`
  );
}

function Vault() {
  const [records, setRecords] = useState([]);
  const [newSecret, setNewSecret] = useState(null);
  const [error, setError] = useState(null);

  const refresh = useCallback(() => {
    ListRecords()
      .then((rs) => {
        setRecords(rs || []);
        setError(null);
      })
      .catch((err) => setError(String(err)));
  }, []);

  useEffect(() => {
    refresh();
    const timer = setInterval(refresh, 2000);
    return () => clearInterval(timer);
  }, [refresh]);

  const handleAdd = useCallback(() => {
    AddSecret()
      .then((secret) => {
        setNewSecret(secret);
        setError(null);
      })
      .catch((err) => setError(String(err)));
  }, []);

  const handleDelete = useCallback((secret) => {
    RemoveKey(secret)
      .then(() => {
        if (secret === newSecret) setNewSecret(null);
        refresh();
      })
      .catch((err) => setError(String(err)));
  }, [newSecret, refresh]);

  return (
    <section className="h-full overflow-y-auto p-5">
      <div className="flex items-center justify-between gap-4">
        <h1 className="text-2xl font-semibold">Vault</h1>
        <button className="btn btn-primary btn-sm" onClick={handleAdd} aria-label="新增 secret">
          +
        </button>
      </div>
      {newSecret && (
        <div className="alert mt-4 py-3 text-sm">
          <span>新 secret：<code className="break-all font-semibold">{newSecret}</code></span>
        </div>
      )}
      <div className="divider my-4" />
      {error ? (
        <p className="text-sm text-error">记录读取失败：{error}</p>
      ) : records.length === 0 ? (
        <p className="text-sm text-base-content/60">暂无审计记录</p>
      ) : (
        <div className="overflow-x-auto rounded-box border border-base-300 bg-base-100">
          <table className="table table-sm">
            <thead>
              <tr>
                <th>时间</th>
                <th>Role</th>
                <th>Secret</th>
                <th>n</th>
                <th>k</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              {records.map((r, i) => (
                <tr key={`${r.timestamp}-${r.secret}-${i}`}>
                  <td className="whitespace-nowrap">{formatTime(r.timestamp)}</td>
                  <td>{r.role}</td>
                  <td className="break-all">{r.secret}</td>
                  <td>{r.n}</td>
                  <td>{r.k}</td>
                  <td className="text-right">
                    <button className="btn btn-error btn-xs" onClick={() => handleDelete(r.secret)}>
                      Delete
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}

export default Vault;
