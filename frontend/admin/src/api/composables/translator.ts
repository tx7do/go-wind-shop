import { useAccessStore } from "@/stores";
import { newRequestId } from "@/utils/request-id";

export interface TranslateRequest {
  sourceLanguage: string;
  targetLanguage: string;
  content: string;
}

export interface TranslateResponse {
  translatedContent?: string;
  rawContent?: string;
}

function apiBase(): string {
  return (import.meta.env.VITE_APP_API_URL ?? "").replace(/\/$/, "");
}

/**
 * 调用后端 POST /admin/v1/translate 一键翻译文本（支持 Markdown/HTML 链接与代码块保护）。
 */
export async function translateText(req: TranslateRequest): Promise<string> {
  const content = req.content ?? "";
  if (!content.trim()) return "";

  const accessStore = useAccessStore();
  const token = accessStore.accessToken;
  const headers: Record<string, string> = {
    "Content-Type": "application/json",
    "X-Request-ID": newRequestId(),
  };
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }

  const res = await fetch(`${apiBase()}/admin/v1/translate`, {
    method: "POST",
    headers,
    body: JSON.stringify({
      sourceLanguage: req.sourceLanguage,
      targetLanguage: req.targetLanguage,
      content,
    }),
  });
  if (!res.ok) {
    const text = await res.text().catch(() => "");
    throw new Error(text || `translate failed (${res.status})`);
  }
  const data = (await res.json()) as TranslateResponse;
  return data.translatedContent ?? "";
}
