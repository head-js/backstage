import { NavLink } from "react-router-dom";

const items = [
  { path: "/vault", label: "Vault" },
  { path: "/typing", label: "Typing" },
];

export function Sidebar() {
  return (
    <aside className="flex h-full w-44 shrink-0 flex-col border-r border-base-300 bg-base-100">
      <div className="flex h-16 shrink-0 items-center border-b border-base-300 px-5">
        <div>
          <div className="text-sm font-semibold">Backstage Hub</div>
          <div className="mt-1 text-xs text-base-content/60">局域网工作台</div>
        </div>
      </div>
      <nav className="flex-1 overflow-y-auto px-3 py-4" aria-label="主导航">
        <ul className="menu gap-1 p-0">
          {items.map((item) => (
            <li key={item.path}>
              <NavLink
                to={item.path}
                className={({ isActive }) =>
                  isActive ? "active text-sm font-medium" : "text-sm font-medium"
                }
              >
                {item.label}
              </NavLink>
            </li>
          ))}
        </ul>
      </nav>
    </aside>
  );
}
