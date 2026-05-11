import { useEffect, useRef, useState } from "react";
import { PetView } from "../components/PetView";
import { StatusButtons } from "../components/StatusButtons";
import { getPartnerStatus, setStatus } from "../lib/api";
import { connectPartnerSocket } from "../lib/websocket";
import type { Character, PetStatus, User } from "../types";

type Props = {
  user: User;
};

export function DashboardPage({ user }: Props) {
  const [myStatus, setMyStatus] = useState<PetStatus>("sleeping");
  const [partnerCharacter, setPartnerCharacter] = useState<Character | null>(null);
  const [partnerStatus, setPartnerStatus] = useState<PetStatus | null>(null);
  const [error, setError] = useState<string | null>(null);
  const wsRef = useRef<WebSocket | null>(null);

  useEffect(() => {
    let cancelled = false;
    getPartnerStatus(user.id)
      .then((res) => {
        if (cancelled) return;
        if (res.paired) {
          setPartnerCharacter(res.partner_character);
          setPartnerStatus(res.partner_status);
        }
      })
      .catch((err) => setError(err.message));

    const ws = connectPartnerSocket(user.id, (msg) => {
      setPartnerCharacter(msg.partner_character);
      setPartnerStatus(msg.partner_status);
    });
    wsRef.current = ws;

    return () => {
      cancelled = true;
      ws.close();
      wsRef.current = null;
    };
  }, [user.id]);

  async function handleStatusChange(next: PetStatus) {
    const prev = myStatus;
    setMyStatus(next);
    try {
      await setStatus(user.id, next);
    } catch (err: unknown) {
      setError((err as Error).message);
      setMyStatus(prev);
    }
  }

  return (
    <div className="dashboard-page">
      <h1>LineDog</h1>
      <div className="dashboard-page__columns">
        <div className="dashboard-page__column">
          <h2>You</h2>
          <PetView label="me" character={user.character} status={myStatus} />
          <StatusButtons current={myStatus} onChange={handleStatusChange} />
        </div>
        <div className="dashboard-page__column">
          <h2>Partner</h2>
          <PetView
            label="partner"
            character={partnerCharacter}
            status={partnerStatus}
          />
          {!partnerCharacter && <p>Waiting for partner...</p>}
        </div>
      </div>
      {error && <p className="dashboard-page__error">{error}</p>}
    </div>
  );
}
