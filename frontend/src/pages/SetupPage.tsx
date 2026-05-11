import { useState } from "react";
import { ALL_CHARACTERS } from "../types";
import type { Character, Pair, User } from "../types";
import { createPair, createUser, joinPair } from "../lib/api";

type Props = {
  onReady: (user: User, pair: Pair) => void;
};

export function SetupPage({ onReady }: Props) {
  const [nickname, setNickname] = useState("");
  const [character, setCharacter] = useState<Character>("xiaobai");
  const [joinCode, setJoinCode] = useState("");
  const [createdPair, setCreatedPair] = useState<Pair | null>(null);
  const [currentUser, setCurrentUser] = useState<User | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function ensureUser(): Promise<User> {
    if (currentUser) return currentUser;
    const u = await createUser(nickname.trim() || character, character);
    setCurrentUser(u);
    return u;
  }

  async function handleCreatePair() {
    setError(null);
    setBusy(true);
    try {
      const u = await ensureUser();
      const p = await createPair(u.id);
      setCreatedPair(p);
      // Don't navigate yet — wait for partner to join. Poll briefly.
      const interval = window.setInterval(async () => {
        try {
          const partner = await fetch(
            `${import.meta.env.VITE_API_BASE_URL ?? "http://localhost:8080"}/api/partner/status?user_id=${encodeURIComponent(u.id)}`
          ).then((r) => r.json());
          if (partner.paired) {
            window.clearInterval(interval);
            onReady(u, { ...p, user_b_id: "joined" });
          }
        } catch {
          /* ignore */
        }
      }, 1000);
    } catch (err: unknown) {
      setError((err as Error).message);
    } finally {
      setBusy(false);
    }
  }

  async function handleJoinPair() {
    setError(null);
    setBusy(true);
    try {
      const u = await ensureUser();
      const p = await joinPair(u.id, joinCode);
      onReady(u, p);
    } catch (err: unknown) {
      setError((err as Error).message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="setup-page">
      <h1>LineDog Setup</h1>

      <section className="setup-page__section">
        <h2>1. Pick a character</h2>
        <div className="setup-page__characters">
          {ALL_CHARACTERS.map((c) => (
            <button
              key={c}
              className={`setup-page__char${character === c ? " is-active" : ""}`}
              onClick={() => setCharacter(c)}
              disabled={!!currentUser}
            >
              {c}
            </button>
          ))}
        </div>
        <label className="setup-page__field">
          Nickname (optional)
          <input
            value={nickname}
            onChange={(e) => setNickname(e.target.value)}
            placeholder={character}
            disabled={!!currentUser}
          />
        </label>
      </section>

      <section className="setup-page__section">
        <h2>2a. Create a pair code</h2>
        <button onClick={handleCreatePair} disabled={busy || !!createdPair}>
          Create pair code
        </button>
        {createdPair && (
          <div className="setup-page__code">
            Share this code with your partner:
            <strong> {createdPair.code} </strong>
            <div className="setup-page__hint">
              Waiting for partner to join...
            </div>
          </div>
        )}
      </section>

      <section className="setup-page__section">
        <h2>2b. Or join a pair code</h2>
        <input
          value={joinCode}
          onChange={(e) => setJoinCode(e.target.value.toUpperCase())}
          placeholder="ABC123"
          maxLength={6}
        />
        <button onClick={handleJoinPair} disabled={busy || !joinCode}>
          Join pair
        </button>
      </section>

      {error && <p className="setup-page__error">{error}</p>}
    </div>
  );
}
