const base = import.meta.env.VITE_API_URL ?? "";

export async function api<T>(
  path: string,
  init?: RequestInit
): Promise<T> {
  const res = await fetch(`${base}${path}`, {
    ...init,
    credentials: "include",
    headers: {
      "Content-Type": "application/json",
      ...(init?.headers ?? {}),
    },
  });
  if (res.status === 204) return undefined as T;
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    const detail =
      typeof data.detail === "string"
        ? data.detail
        : data.stock
          ? `На складе доступно: ${data.stock.available} (запрошено ${data.stock.requested})`
          : "Ошибка запроса";
    throw new Error(detail);
  }
  return data as T;
}
