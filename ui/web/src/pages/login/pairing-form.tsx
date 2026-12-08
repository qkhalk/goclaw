import { useState, useRef, useEffect, useCallback } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { useTranslation } from "react-i18next";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Methods, PROTOCOL_VERSION } from "@/api/protocol";
import { generateId } from "@/lib/utils";
import { LOCAL_STORAGE_KEYS } from "@/lib/constants";
import { pairingFormSchema, type PairingFormData } from "@/schemas/login.schema";

// Stable per-browser pairing sender: persisted so reconnects reuse the SAME
// pairing request (the gateway dedups pending requests by sender+channel)
// instead of minting a fresh code on every page load.
function getStableSenderID(): string {
  const existing = localStorage.getItem(LOCAL_STORAGE_KEYS.SENDER_ID);
  if (existing) return existing;
  const id =
    typeof crypto.randomUUID === "function"
      ? crypto.randomUUID()
      : `web-${Date.now()}-${Math.random().toString(36).slice(2, 10)}`;
  localStorage.setItem(LOCAL_STORAGE_KEYS.SENDER_ID, id);
  return id;
}

type PairingStatus = "idle" | "connecting" | "pending" | "approved";

interface PairingFormProps {
  onApproved: (senderID: string, userId: string) => void;
}

export function PairingForm({ onApproved }: PairingFormProps) {
  const { t } = useTranslation("login");
  const [code, setCode] = useState<string | null>(null);
  const senderIDRef = useRef<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [status, setStatus] = useState<PairingStatus>("idle");
  // Mirror of `status` for WS callbacks (onclose/onmessage closures capture a
  // stale value otherwise — the handlers are attached once per submit).
  const statusRef = useRef<PairingStatus>("idle");
  const setFormStatus = useCallback((s: PairingStatus) => {
    statusRef.current = s;
    setStatus(s);
  }, []);

  const wsRef = useRef<WebSocket | null>(null);
  const pollRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const { register, handleSubmit, watch } = useForm<PairingFormData>({
    resolver: zodResolver(pairingFormSchema),
    defaultValues: { userId: "" },
  });

  const userId = watch("userId");

  useEffect(() => {
    return () => {
      if (pollRef.current) clearTimeout(pollRef.current);
      if (wsRef.current) wsRef.current.close();
    };
  }, []);

  const handleApproved = useCallback(
    (sid: string) => {
      setFormStatus("approved");
      if (pollRef.current) clearTimeout(pollRef.current);
      if (wsRef.current) wsRef.current.close();
      onApproved(sid, userId.trim());
    },
    [userId, onApproved, setFormStatus],
  );

  const onValid = (data: PairingFormData) => {
    setError(null);
    setFormStatus("connecting");

    const proto = window.location.protocol === "https:" ? "wss:" : "ws:";
    const wsUrl =
      import.meta.env.VITE_WS_URL || `${proto}//${window.location.host}/ws`;
    const ws = new WebSocket(wsUrl);
    wsRef.current = ws;

    ws.onopen = () => {
      const id = generateId();
      ws.send(
        JSON.stringify({
          type: "req",
          id,
          method: Methods.CONNECT,
          params: {
            user_id: data.userId.trim(),
            sender_id: getStableSenderID(),
            protocolVersion: PROTOCOL_VERSION,
          },
        }),
      );
    };

    ws.onmessage = (event) => {
      let frame: {
        type: string;
        id?: string;
        ok?: boolean;
        payload?: Record<string, unknown>;
      };
      try {
        frame = JSON.parse(event.data as string);
      } catch {
        return;
      }

      if (frame.type !== "res" || !frame.ok || !frame.payload) return;

      const payload = frame.payload;

      if (
        payload.status === "pending_pairing" &&
        payload.pairing_code &&
        payload.sender_id
      ) {
        setCode(payload.pairing_code as string);
        const sid = payload.sender_id as string;
        senderIDRef.current = sid;
        // Canonical: the gateway dedups by sender, so the returned sender
        // (== the stable one we sent, once the gateway honors it) is the
        // identity future reconnects must reuse.
        localStorage.setItem(LOCAL_STORAGE_KEYS.SENDER_ID, sid);
        setFormStatus("pending");
        startPolling(ws, sid);
        return;
      }

      // Pending request expired (TTL) — reset so the user can request a fresh
      // code instead of staring at a dead one forever.
      if (payload.status === "expired" && statusRef.current === "pending") {
        if (pollRef.current) clearTimeout(pollRef.current);
        ws.close();
        setFormStatus("idle");
        setCode(null);
        senderIDRef.current = null;
        setError(t("pairing.errorExpired"));
        return;
      }

      if (payload.status === "approved" && senderIDRef.current) {
        handleApproved(senderIDRef.current);
      }
    };

    ws.onclose = () => {
      if (statusRef.current === "pending") {
        setError(t("pairing.errorConnectionLost"));
        setFormStatus("idle");
        setCode(null);
      } else if (statusRef.current === "connecting") {
        setError(t("pairing.errorCannotConnect"));
        setFormStatus("idle");
      }
    };

    ws.onerror = () => {};
  };

  function startPolling(ws: WebSocket, sid: string) {
    const poll = () => {
      if (ws.readyState !== WebSocket.OPEN) return;
      const id = generateId();
      ws.send(
        JSON.stringify({
          type: "req",
          id,
          method: Methods.BROWSER_PAIRING_STATUS,
          params: { sender_id: sid },
        }),
      );
      pollRef.current = setTimeout(poll, 3000);
    };
    pollRef.current = setTimeout(poll, 3000);
  }

  function handleCancel() {
    if (pollRef.current) clearTimeout(pollRef.current);
    if (wsRef.current) wsRef.current.close();
    setCode(null);
    senderIDRef.current = null;
    setFormStatus("idle");
  }

  // Waiting for admin approval
  if (code && status === "pending") {
    return <PairingCodeDisplay code={code} onCancel={handleCancel} />;
  }

  // Approved
  if (status === "approved") {
    return (
      <p className="text-center text-sm text-green-600">
        {t("pairing.approved")}
      </p>
    );
  }

  // Request form
  return (
    <form onSubmit={handleSubmit(onValid)} className="space-y-4">
      {error && (
        <p className="text-center text-sm text-destructive">{error}</p>
      )}

      <div className="space-y-2">
        <Label htmlFor="pairingUserId" className="text-sm font-medium">
          {t("pairing.userId")}
        </Label>
        <Input
          id="pairingUserId"
          type="text"
          {...register("userId")}
          placeholder={t("pairing.userIdPlaceholder")}
          className="text-base md:text-sm"
          autoFocus
        />
      </div>

      <p className="text-xs text-muted-foreground">
        {t("pairing.noTokenNeeded")}
      </p>

      <button
        type="submit"
        disabled={status === "connecting"}
        className="inline-flex h-9 w-full items-center justify-center rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-foreground shadow transition-colors hover:bg-primary/90 disabled:pointer-events-none disabled:opacity-50"
      >
        {status === "connecting" ? t("pairing.connecting") : t("pairing.requestAccess")}
      </button>
    </form>
  );
}

function PairingCodeDisplay({
  code,
  onCancel,
}: {
  code: string;
  onCancel: () => void;
}) {
  const { t } = useTranslation("login");
  return (
    <div className="space-y-4">
      <p className="text-center text-sm text-muted-foreground">
        {t("pairing.askAdmin")}
      </p>

      <div className="flex justify-center gap-1.5">
        {code.split("").map((char, i) => (
          <span
            key={i}
            className="flex h-10 w-8 items-center justify-center rounded-md border bg-muted font-mono text-lg font-bold"
          >
            {char}
          </span>
        ))}
      </div>

      <p className="text-center text-xs text-muted-foreground">
        {t("pairing.orRun")}{" "}
        <code className="rounded bg-muted px-1.5 py-0.5">
          goclaw pairing approve {code}
        </code>
      </p>

      <div className="flex items-center justify-center gap-2 text-sm text-muted-foreground">
        <span className="inline-block h-2 w-2 animate-pulse rounded-full bg-amber-500" />
        {t("pairing.waitingForApproval")}
      </div>

      <button
        type="button"
        onClick={onCancel}
        className="inline-flex h-9 w-full items-center justify-center rounded-md border px-4 py-2 text-sm font-medium transition-colors hover:bg-accent"
      >
        {t("pairing.cancel")}
      </button>
    </div>
  );
}
