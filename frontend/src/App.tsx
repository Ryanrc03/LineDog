import { useState } from "react";
import { SetupPage } from "./pages/SetupPage";
import { DashboardPage } from "./pages/DashboardPage";
import type { Pair, User } from "./types";

export function App() {
  const [user, setUser] = useState<User | null>(null);
  const [pair, setPair] = useState<Pair | null>(null);

  if (!user || !pair) {
    return (
      <SetupPage
        onReady={(u, p) => {
          setUser(u);
          setPair(p);
        }}
      />
    );
  }

  return <DashboardPage user={user} />;
}
