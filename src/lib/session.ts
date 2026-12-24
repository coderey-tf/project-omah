import crypto from "crypto";

export interface OmahSession {
  id: string;
  displayName: string;
  role: string;
  householdId: string;
  email: string;
}

function getSessionSecret(): string | null {
  const secret = process.env.SESSION_SECRET;
  if (secret && secret.length >= 16) return secret;
  if (process.env.NODE_ENV !== "production") {
    return "dev-only-insecure-session-secret-change-me";
  }
  return null;
}

/**
 * Signs a session payload using HMAC-SHA256.
 * Format: <base64url(json)>.<base64url(signature)>
 */
export function signSessionCookie(session: OmahSession): string {
  const secret = getSessionSecret();
  if (!secret) {
    throw new Error("SESSION_SECRET belum dikonfigurasi (minimal 16 karakter) di .env");
  }

  const payload = Buffer.from(JSON.stringify(session), "utf8").toString("base64url");
  const sig = crypto.createHmac("sha256", secret).update(payload).digest("base64url");
  return `${payload}.${sig}`;
}

/**
 * Verifies an HMAC-SHA256 signed omah_session cookie.
 * Returns null if missing, malformed, or tampered.
 */
export function verifySessionCookie(raw: string | undefined | null): OmahSession | null {
  if (!raw) return null;
  const secret = getSessionSecret();
  if (!secret) return null;

  const decoded = raw.includes("%") ? decodeURIComponent(raw) : raw;
  const dotIdx = decoded.indexOf(".");
  if (dotIdx <= 0) return null;

  const payload = decoded.slice(0, dotIdx);
  const sig = decoded.slice(dotIdx + 1);
  if (!payload || !sig) return null;

  const expectedSig = crypto.createHmac("sha256", secret).update(payload).digest("base64url");
  const sigBuf = Buffer.from(sig, "utf8");
  const expectedBuf = Buffer.from(expectedSig, "utf8");

  if (sigBuf.length !== expectedBuf.length) return null;
  if (!crypto.timingSafeEqual(sigBuf, expectedBuf)) return null;

  try {
    const parsed = JSON.parse(Buffer.from(payload, "base64url").toString("utf8"));
    if (!parsed?.id || !parsed?.householdId) return null;
    return parsed as OmahSession;
  } catch {
    return null;
  }
}
