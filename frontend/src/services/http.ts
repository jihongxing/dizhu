export class HttpError extends Error {
  constructor(
    message: string,
    public readonly status: number
  ) {
    super(message);
  }
}

const apiBaseUrl = import.meta.env.VITE_API_BASE_URL || "http://127.0.0.1:8082";
const apiUserToken = import.meta.env.VITE_API_USER_TOKEN || "";

export async function fetchJson<T>(
  path: string,
  init?: RequestInit
): Promise<T> {
  const response = await fetch(`${apiBaseUrl}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...(apiUserToken ? { Authorization: `Bearer ${apiUserToken}` } : {}),
      ...(init?.headers || {})
    }
  });

  if (!response.ok) {
    throw new HttpError(`Request failed: ${response.status}`, response.status);
  }

  if (response.status === 204) {
    return undefined as T;
  }

  const text = await response.text();

  if (!text) {
    return undefined as T;
  }

  return JSON.parse(text) as T;
}

export { apiBaseUrl };
