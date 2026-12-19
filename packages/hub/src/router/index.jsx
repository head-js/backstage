import { Navigate, Route, Routes } from "react-router-dom";
import { AppShell } from "../layout/AppShell";
import Vault from "../pages/Vault";
import Typing from "../pages/Typing";

export function AppRouter() {
  return (
    <Routes>
      <Route element={<AppShell />}>
        <Route index element={<Navigate to="/vault" replace />} />
        <Route path="/vault" element={<Vault />} />
        <Route path="/typing" element={<Typing />} />
        <Route path="*" element={<Navigate to="/vault" replace />} />
      </Route>
    </Routes>
  );
}
