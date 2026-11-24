import { authService } from "./authService";
import { API_BASE } from "@/constants/miscellaneous";

/**
 * Clears the session and lets the app know. Used when the server rejects our
 * token — otherwise the UI keeps looking signed in while every authenticated
 * request quietly fails, and only a manual logout recovers.
 */
function handleRejectedToken() {
  authService.logout();
  window.dispatchEvent(new Event("auth-changed"));
}

export async function authenticatedFetch(
  url: string,
  options: RequestInit = {},
): Promise<Response> {
  const savedAuth = authService.loadAuth();

  if (!savedAuth) {
    throw new Error("Not authenticated");
  }

  const response = await fetch(`${API_BASE}${url}`, {
    ...options,
    headers: {
      ...options.headers,
      Authorization: `Bearer ${savedAuth.token}`,
      "Content-Type": "application/json",
    },
  });

  if (response.status === 401) {
    handleRejectedToken();
  }

  return response;
}

/**
 * Sends an authenticated request and throws, with the server's message, when
 * it fails. For writes whose response body the caller does not need.
 */
export async function authenticatedRequest(
  url: string,
  method: string,
  body?: unknown,
): Promise<Response> {
  const response = await authenticatedFetch(url, {
    method,
    body: body === undefined ? undefined : JSON.stringify(body),
  });

  if (!response.ok) {
    let message = `${method} ${url} failed (HTTP ${response.status})`;
    try {
      const data = await response.json();
      if (data?.error) message = data.error;
    } catch {
      // Not a JSON error body; keep the generic message.
    }
    throw new Error(message);
  }
  return response;
}
