import { get } from './request';
import { getApiBaseUrl } from './api-base';

export type ExportFormat = 'markdown' | 'pdf' | 'docx' | 'xlsx';

export interface ExportCapability {
  available: boolean;
  engine: string;
  reason?: string;
  maxContentBytes: number;
  timeoutSeconds: number;
}

export interface ExportCapabilities {
  markdown: ExportCapability;
  pdf: ExportCapability;
  docx: ExportCapability;
  xlsx: ExportCapability;
}

export interface ChatDocumentEvidenceRef {
  query?: string;
  section_heading?: string;
  knowledge_base_id?: string;
  knowledge_id?: string;
  chunk_id?: string;
  source_title?: string;
  score?: number;
  content_checksum?: string;
}

export interface ChatDocumentEvidenceSourceSummary {
  knowledge_base_id?: string;
  knowledge_id?: string;
  source_title?: string;
  chunk_count?: number;
  max_score?: number;
}

export interface ChatDocumentEvidenceSummary {
  ref_count?: number;
  knowledge_base_count?: number;
  knowledge_count?: number;
  chunk_count?: number;
  sources?: ChatDocumentEvidenceSourceSummary[];
}

export interface ChatDocumentArtifactExportPayload {
  content_snapshot?: string;
  evidence_refs?: ChatDocumentEvidenceRef[];
  evidence_summary?: ChatDocumentEvidenceSummary | null;
}

export interface ChatExportContentSource {
  content?: string | null;
  final_document_content?: string | null;
  chat_document_artifact?: ChatDocumentArtifactExportPayload | null;
}

/**
 * 从 Markdown 内容提取“主题”，用于生成以内容主题命名的导出文件名。
 * 优先取第一个 Markdown 标题，其次取第一段有意义的正文短句。
 */
export const deriveExportTopic = (content: string): string => {
  if (typeof content !== 'string') return '';
  const lines = content.split(/\r?\n/);

  const heading = lines
    .map((line) => line.trim())
    .find((line) => /^#{1,6}\s+/.test(line));
  if (heading) {
    return cleanTopicForFilename(heading.replace(/^#{1,6}\s+/, ''));
  }

  const firstLine = lines
    .map((line) => line.trim())
    .find((line) => {
      if (!line) return false;
      if (/^(#{1,6}\s)/.test(line)) return false;
      if (/^(-{3,}|\*{3,}|_{3,})$/.test(line)) return false;
      if (/^(```|~~~)/.test(line)) return false;
      return true;
    });
  if (!firstLine) return '';

  const cleaned = firstLine
    .replace(/^(>[\s>]*)+/, '')
    .replace(/^[-*+]\s+(\[[ xX]\s+)?/, '')
    .replace(/^\d+[.)、．]\s*/, '')
    .replace(/!\[[^\]]*\]\([^)]*\)/g, '')
    .replace(/\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/[*_`~]/g, '')
    .trim();
  return cleanTopicForFilename(cleaned);
};

const cleanTopicForFilename = (raw: string): string => {
  const MAX = 50;
  let s = (raw || '')
    .replace(/^\s*(一|二|三|四|五|六|七|八|九|十|十一|十二|十三|十四|十五)?[、)）.．]\s*/,
      '')
    .replace(/[，。；：！？、,.:;!?"'“”‘’()（）\[\]{}【】]/g, '')
    .replace(/[\\/:*?<>|\u0000-\u001f]/g, '')
    .replace(/[\s\u3000]+/g, ' ')
    .trim();
  if (!s) return '';
  if (s.length > MAX) s = s.slice(0, MAX).replace(/\s+$/, '');
  return s;
};

/**
 * 按“内容主题”生成导出文件名前缀：
 * 优先调用方传入的 prefix，其次从内容推导主题，最后回退到默认名。
 * 后端会在此基础上追加时间戳与扩展名。
 */
export const deriveExportFilename = (
  content: string,
  prefix?: string,
  fallback = '对话导出',
): string => {
  const base = (prefix || '').trim();
  if (base) return base;
  const topic = deriveExportTopic(content);
  return topic || fallback;
};

/**
 * 触发浏览器下载
 */
export const triggerDownload = (blob: Blob, filename: string): void => {
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
  URL.revokeObjectURL(url);
};

// ============================================================
// 后端导出能力缓存
// ============================================================
const capabilityCache = new Map<string, ExportCapabilities>();

const EXPORT_EXTENSION_MAP: Record<ExportFormat, string> = {
  markdown: 'md',
  pdf: 'pdf',
  docx: 'docx',
  xlsx: 'xlsx',
};

const EVIDENCE_APPENDIX_HEADING = '## 本地知识库引用附录';

const buildExportApiBase = (apiBase?: string): string => {
  return typeof apiBase === 'string' && apiBase.trim() ? apiBase.trim() : '/api/v1/export';
};

/**
 * 查询后端导出能力。
 * 当能力探测失败时保留默认可用状态，避免探测异常直接屏蔽导出入口。
 */
export const getExportCapabilities = async (apiBase?: string): Promise<ExportCapabilities> => {
  const exportApiBase = buildExportApiBase(apiBase);
  const cached = capabilityCache.get(exportApiBase);
  if (cached) return cached;
  try {
    const res = await get(`${exportApiBase}/capabilities`);
    const data = (res as any).data?.data || (res as any).data;
    const capabilities = {
      markdown: normalizeCapability(data?.markdown, true, 'builtin', 2 * 1024 * 1024, 5),
      pdf: normalizeCapability(data?.pdf, false, 'chromium', 1024 * 1024, 45),
      docx: normalizeCapability(data?.docx, false, 'pandoc', 1024 * 1024, 30),
      xlsx: normalizeCapability(data?.xlsx, true, 'excelize', 1024 * 1024, 10),
    };
    capabilityCache.set(exportApiBase, capabilities);
    return capabilities;
  } catch {
    const fallbackCapabilities = {
      markdown: normalizeCapability(undefined, true, 'builtin', 2 * 1024 * 1024, 5),
      pdf: normalizeCapability(undefined, true, 'chromium', 1024 * 1024, 45),
      docx: normalizeCapability(undefined, true, 'pandoc', 1024 * 1024, 30),
      xlsx: normalizeCapability(undefined, true, 'excelize', 1024 * 1024, 10),
    };
    capabilityCache.set(exportApiBase, fallbackCapabilities);
    return fallbackCapabilities;
  }
};

const normalizeCapability = (
  raw: any,
  fallbackAvailable: boolean,
  fallbackEngine: string,
  fallbackMaxContentBytes: number,
  fallbackTimeoutSeconds: number,
): ExportCapability => ({
  available: raw?.available ?? fallbackAvailable,
  engine: raw?.engine || raw?.tool || fallbackEngine,
  reason: raw?.reason,
  maxContentBytes: raw?.max_content_bytes ?? fallbackMaxContentBytes,
  timeoutSeconds: raw?.timeout_seconds ?? fallbackTimeoutSeconds,
});

/**
 * 通过原生 fetch 调用导出接口，以便在拿到 blob 的同时读取
 * Content-Disposition 响应头（全局 axios 实例的响应拦截器会抹掉响应头，
 * 拿不到这里需要的服务端文件名）。
 */
export interface ExportMessageSource {
  sessionId: string;
  messageId: string;
}

const postExportDocument = async (
  content: string,
  format: ExportFormat,
  prefix: string,
  exportApiBase?: string,
  source?: ExportMessageSource,
): Promise<{ blob: Blob; filename?: string }> => {
  const token = localStorage.getItem('weknora_token');
  const tenantId = localStorage.getItem('weknora_selected_tenant_id');
  const res = await fetch(`${getApiBaseUrl()}${buildExportApiBase(exportApiBase)}/document`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...(tenantId ? { 'X-Tenant-ID': tenantId } : {}),
    },
    body: JSON.stringify({
      content,
      format,
      filename_prefix: prefix,
      session_id: source?.sessionId,
      message_id: source?.messageId,
    }),
  });

  const blob = await res.blob();
  if (!res.ok || (blob.type || '').toLowerCase().includes('json')) {
    const text = await blob.text();
    try {
      const parsed = JSON.parse(text);
      if (parsed?.error || parsed?.message) {
        return Promise.reject({ status: 400, message: parsed?.error?.message || parsed?.error || parsed?.message });
      }
    } catch {
      // 非 JSON 按原文抛错
    }
    return Promise.reject({ status: 400, message: text });
  }

  return {
    blob,
    filename: extractFilenameFromDisposition(res.headers.get('Content-Disposition') ?? undefined) || undefined,
  };
};

/**
 * 通过统一后端接口导出文档。
 */
const exportViaBackend = async (
  content: string,
  format: ExportFormat,
  prefix: string,
  exportApiBase?: string,
  source?: ExportMessageSource,
): Promise<void> => {
  let result: { blob: Blob; filename?: string };
  try {
    result = await postExportDocument(content, format, prefix, exportApiBase, source);
  } catch (error) {
    throw normalizeExportError(error);
  }

  const { blob, filename } = result;
  if (blob.size === 0) {
    throw new Error('Backend returned empty or invalid response');
  }

  // 优先使用服务端文件名（服务端基于同一前缀补齐时间戳与扩展名），
  // 解析不到时回退到本地同构命名，保证命名与后端策略一致。
  const downloadFilename = filename || buildFallbackFilename(prefix, format);
  triggerDownload(blob, downloadFilename);
};

/**
 * 导出为 Markdown 文件。
 */
export const exportAsMarkdown = async (content: string, prefix?: string, exportApiBase?: string): Promise<void> => {
  await exportViaBackend(content, 'markdown', deriveExportFilename(content, prefix), exportApiBase);
};

/**
 * 导出为 PDF 文件。
 */
export const exportAsPDF = async (
  content: string, prefix?: string, exportApiBase?: string, source?: ExportMessageSource,
): Promise<void> => {
  await exportViaBackend(content, 'pdf', deriveExportFilename(content, prefix), exportApiBase, source);
};

/**
 * 导出为 Word DOCX 文件。
 */
export const exportAsWord = async (
  content: string, prefix?: string, exportApiBase?: string, source?: ExportMessageSource,
): Promise<void> => {
  await exportViaBackend(content, 'docx', deriveExportFilename(content, prefix), exportApiBase, source);
};

/**
 * 导出为 XLSX 文件。
 */
export const exportAsXLSX = async (content: string, prefix?: string, exportApiBase?: string): Promise<void> => {
  await exportViaBackend(content, 'xlsx', deriveExportFilename(content, prefix), exportApiBase);
};

export const appendChatDocumentEvidenceAppendix = (
  content: string,
  artifact?: ChatDocumentArtifactExportPayload | null,
): string => {
  const normalizedContent = typeof content === 'string' ? content.trim() : '';
  if (!normalizedContent) {
    return '';
  }
  if (normalizedContent.includes(EVIDENCE_APPENDIX_HEADING)) {
    return normalizedContent;
  }

  const evidenceRefs = normalizeEvidenceRefs(artifact?.evidence_refs);
  const evidenceSummary = normalizeEvidenceSummary(artifact?.evidence_summary);
  if (evidenceRefs.length === 0 && !evidenceSummary) {
    return normalizedContent;
  }

  const appendixSections = [EVIDENCE_APPENDIX_HEADING];
  if (evidenceSummary) {
    appendixSections.push(buildEvidenceSummaryBlock(evidenceSummary));
  }
  if (evidenceRefs.length > 0) {
    appendixSections.push(buildEvidenceDetailsBlock(evidenceRefs));
  }

  return `${normalizedContent}\n\n${appendixSections.filter(Boolean).join('\n\n')}`.trim();
};

export const resolveChatExportContent = (
  source?: ChatExportContentSource | null,
  fallbackContent = '',
): string => {
  const normalizedFallback = typeof fallbackContent === 'string' ? fallbackContent.trim() : '';
  const artifact = source?.chat_document_artifact || null;

  const finalDocument = typeof source?.final_document_content === 'string'
    ? source.final_document_content.trim()
    : '';
  if (finalDocument) {
    return appendChatDocumentEvidenceAppendix(finalDocument, artifact);
  }

  const artifactSnapshot = typeof artifact?.content_snapshot === 'string'
    ? artifact.content_snapshot.trim()
    : '';
  if (artifactSnapshot) {
    return appendChatDocumentEvidenceAppendix(artifactSnapshot, artifact);
  }

  const messageContent = typeof source?.content === 'string' ? source.content.trim() : '';
  if (messageContent) {
    return appendChatDocumentEvidenceAppendix(messageContent, artifact);
  }

  if (!normalizedFallback) {
    return '';
  }

  return appendChatDocumentEvidenceAppendix(normalizedFallback, artifact);
};

const normalizeExportError = (error: any): Error => {
  const message = error?.error?.message || error?.message || 'Backend export failed';
  const requestId = error?.error?.details?.request_id || error?.details?.request_id;
  if (!requestId) {
    return new Error(message);
  }
  return new Error(`${message} (Request ID: ${requestId})`);
};

const extractFilenameFromDisposition = (contentDisposition?: string): string | null => {
  if (!contentDisposition) {
    return null;
  }

  const utf8Match = contentDisposition.match(/filename\*=UTF-8''([^;]+)/i);
  if (utf8Match?.[1]) {
    try {
      return decodeURIComponent(utf8Match[1]);
    } catch {
      return utf8Match[1];
    }
  }

  const plainMatch = contentDisposition.match(/filename="?([^";]+)"?/i);
  return plainMatch?.[1] || null;
};

const buildFallbackFilename = (prefix: string, format: ExportFormat): string => {
  const now = new Date();
  const pad = (value: number) => String(value).padStart(2, '0');
  const timestamp = `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}_${pad(now.getHours())}${pad(now.getMinutes())}${pad(now.getSeconds())}`;
  return `${prefix}_${timestamp}.${EXPORT_EXTENSION_MAP[format]}`;
};

const normalizeEvidenceRefs = (refs?: ChatDocumentEvidenceRef[] | null): ChatDocumentEvidenceRef[] => {
  if (!Array.isArray(refs) || refs.length === 0) {
    return [];
  }
  const uniqueRefs = new Map<string, ChatDocumentEvidenceRef>();
  refs.forEach((ref) => {
    if (!ref || typeof ref !== 'object') {
      return;
    }
    const normalized: ChatDocumentEvidenceRef = {
      query: normalizeEvidenceString(ref.query),
      section_heading: normalizeEvidenceString(ref.section_heading),
      knowledge_base_id: normalizeEvidenceString(ref.knowledge_base_id),
      knowledge_id: normalizeEvidenceString(ref.knowledge_id),
      chunk_id: normalizeEvidenceString(ref.chunk_id),
      source_title: normalizeEvidenceString(ref.source_title),
      score: typeof ref.score === 'number' ? ref.score : undefined,
      content_checksum: normalizeEvidenceString(ref.content_checksum),
    };
    if (!normalized.knowledge_base_id && !normalized.knowledge_id && !normalized.chunk_id && !normalized.query) {
      return;
    }
    const key = [
      normalized.section_heading,
      normalized.query,
      normalized.knowledge_base_id,
      normalized.knowledge_id,
      normalized.chunk_id,
      normalized.content_checksum,
    ].join('|');
    if (!uniqueRefs.has(key)) {
      uniqueRefs.set(key, normalized);
    }
  });
  return Array.from(uniqueRefs.values());
};

const normalizeEvidenceSummary = (summary?: ChatDocumentEvidenceSummary | null): ChatDocumentEvidenceSummary | null => {
  if (!summary || typeof summary !== 'object') {
    return null;
  }
  return {
    ref_count: normalizeCount(summary.ref_count),
    knowledge_base_count: normalizeCount(summary.knowledge_base_count),
    knowledge_count: normalizeCount(summary.knowledge_count),
    chunk_count: normalizeCount(summary.chunk_count),
    sources: Array.isArray(summary.sources)
      ? summary.sources
          .map((source) => ({
            knowledge_base_id: normalizeEvidenceString(source?.knowledge_base_id),
            knowledge_id: normalizeEvidenceString(source?.knowledge_id),
            source_title: normalizeEvidenceString(source?.source_title),
            chunk_count: normalizeCount(source?.chunk_count),
            max_score: typeof source?.max_score === 'number' ? source.max_score : undefined,
          }))
          .filter((source) => source.source_title || source.knowledge_id || source.knowledge_base_id)
      : [],
  };
};

const buildEvidenceSummaryBlock = (summary: ChatDocumentEvidenceSummary): string => {
  const lines = ['摘要：'];
  const refCount = normalizeCount(summary.ref_count);
  const knowledgeBaseCount = normalizeCount(summary.knowledge_base_count);
  const knowledgeCount = normalizeCount(summary.knowledge_count);
  const chunkCount = normalizeCount(summary.chunk_count);
  lines.push(`- 引用条目数：${refCount}`);
  lines.push(`- 涉及知识库数：${knowledgeBaseCount}`);
  lines.push(`- 涉及文档数：${knowledgeCount}`);
  lines.push(`- 涉及 Chunk 数：${chunkCount}`);
  if (summary.sources && summary.sources.length > 0) {
    lines.push('- 主要来源：');
    summary.sources.slice(0, 5).forEach((source, index) => {
      const label = source.source_title || source.knowledge_id || source.knowledge_base_id || `来源 ${index + 1}`;
      const chunkCountLabel = normalizeCount(source.chunk_count);
      const scoreLabel = typeof source.max_score === 'number' ? `，最高分 ${source.max_score.toFixed(3)}` : '';
      lines.push(`  ${index + 1}. ${label}（Chunk ${chunkCountLabel}${scoreLabel}）`);
    });
  }
  return lines.join('\n');
};

const buildEvidenceDetailsBlock = (refs: ChatDocumentEvidenceRef[]): string => {
  const lines = ['明细：'];
  refs.forEach((ref, index) => {
    const sourceTitle = ref.source_title || ref.knowledge_id || ref.chunk_id || `引用 ${index + 1}`;
    lines.push(`${index + 1}. 来源：${sourceTitle}`);
    if (ref.section_heading) {
      lines.push(`   章节：${ref.section_heading}`);
    }
    if (ref.query) {
      lines.push(`   检索问题：${ref.query}`);
    }
    if (ref.knowledge_base_id) {
      lines.push(`   知识库 ID：${ref.knowledge_base_id}`);
    }
    if (ref.knowledge_id) {
      lines.push(`   文档 ID：${ref.knowledge_id}`);
    }
    if (ref.chunk_id) {
      lines.push(`   Chunk ID：${ref.chunk_id}`);
    }
    if (typeof ref.score === 'number') {
      lines.push(`   相关度：${ref.score.toFixed(3)}`);
    }
  });
  return lines.join('\n');
};

const normalizeEvidenceString = (value: unknown): string => {
  return typeof value === 'string' ? value.trim() : '';
};

const normalizeCount = (value: unknown): number => {
  return typeof value === 'number' && Number.isFinite(value) ? value : 0;
};
