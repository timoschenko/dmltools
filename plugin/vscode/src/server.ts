// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

import * as fs from "node:fs";
import * as path from "node:path";

export type PlatformKey =
  | "linux-x64"
  | "linux-arm64"
  | "darwin-x64"
  | "darwin-arm64"
  | "win32-x64";

export const BINARY_NAME = "dmlsp";

export function resolvePlatformKey(
  platform: NodeJS.Platform,
  arch: string,
): PlatformKey | undefined {
  switch (`${platform}:${arch}`) {
    case "linux:x64":
      return "linux-x64";
    case "linux:arm64":
      return "linux-arm64";
    case "darwin:x64":
      return "darwin-x64";
    case "darwin:arm64":
      return "darwin-arm64";
    case "win32:x64":
      return "win32-x64";
    default:
      return undefined;
  }
}

export function binaryFilename(platform: NodeJS.Platform): string {
  return platform === "win32" ? `${BINARY_NAME}.exe` : BINARY_NAME;
}

export function isRegularFile(filePath: string): boolean {
  try {
    return fs.statSync(filePath).isFile();
  } catch {
    return false;
  }
}

export function isExecutableFile(
  filePath: string,
  platform: NodeJS.Platform = process.platform,
): boolean {
  if (!isRegularFile(filePath)) {
    return false;
  }
  if (platform === "win32") {
    return true;
  }
  try {
    fs.accessSync(filePath, fs.constants.X_OK);
    return true;
  } catch {
    return false;
  }
}

export function findExecutableOnPath(
  binary: string,
  envPath: string | undefined = process.env.PATH,
  exists?: (p: string) => boolean,
  platform: NodeJS.Platform = process.platform,
): string | undefined {
  if (!envPath) {
    return undefined;
  }
  const pathApi = platform === "win32" ? path.win32 : path.posix;
  const checkExists = exists ?? ((p: string) => isExecutableFile(p, platform));
  for (const dir of envPath.split(pathApi.delimiter)) {
    const cleanDir =
      platform === "win32" ? dir.replace(/^"(.*)"$/, "$1") : dir;
    if (!cleanDir) {
      continue;
    }
    const candidate = pathApi.join(cleanDir, binary);
    if (checkExists(candidate)) {
      return candidate;
    }
  }
  return undefined;
}

export interface ResolveServerBinaryOptions {
  configuredPath?: string;
  extensionPath: string;
  platform?: NodeJS.Platform;
  arch?: string;
  envPath?: string;
  existsSync?: (p: string) => boolean;
}

export interface ResolvedServerBinary {
  command: string;
  source: "configured" | "bundled" | "path";
}

export function resolveServerBinary(
  opts: ResolveServerBinaryOptions,
): ResolvedServerBinary {
  const configured = opts.configuredPath?.trim();
  if (configured) {
    return { command: configured, source: "configured" };
  }

  const platform = opts.platform ?? process.platform;
  const arch = opts.arch ?? process.arch;
  const pathApi = platform === "win32" ? path.win32 : path.posix;
  const bundledExists = opts.existsSync ?? isRegularFile;
  const filename = binaryFilename(platform);
  const platformKey = resolvePlatformKey(platform, arch);

  let bundledPath: string | undefined;
  if (platformKey) {
    bundledPath = pathApi.join(opts.extensionPath, "bin", platformKey, filename);
    if (bundledExists(bundledPath)) {
      return { command: bundledPath, source: "bundled" };
    }
  }

  const pathBinary = findExecutableOnPath(
    filename,
    opts.envPath !== undefined ? opts.envPath : process.env.PATH,
    opts.existsSync,
    platform,
  );
  if (pathBinary) {
    return { command: pathBinary, source: "path" };
  }

  const locationHint = bundledPath
    ? `checked bundled binary at ${bundledPath} and PATH`
    : `no bundled binary for ${platform}/${arch}; checked PATH`;
  throw new Error(
    `Unable to locate ${BINARY_NAME} (${locationHint}). Configure "dml.server.path" or install ${BINARY_NAME} on PATH.`,
  );
}

export function ensureExecutable(
  filePath: string,
  platform: NodeJS.Platform = process.platform,
): void {
  if (platform === "win32") {
    return;
  }
  try {
    if (isRegularFile(filePath) && !isExecutableFile(filePath, platform)) {
      fs.chmodSync(filePath, 0o755);
    }
  } catch {
    // Best-effort permission check; spawning will surface real errors.
  }
}

export interface DmlspFormatConfig {
  enable?: boolean;
  lineLength?: number;
  fast?: boolean;
}

export type DefinePrimitive = boolean | number | string | null;

export interface DmlspConfig {
  include?: unknown;
  define?: unknown;
  format?: unknown;
}

function isPlainObject(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function toPlainValue(value: unknown): unknown {
  if (Array.isArray(value)) {
    return value.map((item) => toPlainValue(item));
  }
  if (isPlainObject(value)) {
    const out: Record<string, unknown> = {};
    for (const [k, v] of Object.entries(value)) {
      if (v !== undefined) {
        out[k] = toPlainValue(v);
      }
    }
    return out;
  }
  return value;
}

export function buildDmlspSettings(raw: {
  include?: unknown;
  define?: unknown;
  format?: unknown;
}): DmlspConfig {
  const result: DmlspConfig = {};

  if (raw.include !== undefined) {
    if (!isPlainObject(raw.include) || Object.keys(raw.include).length > 0) {
      result.include = toPlainValue(raw.include);
    }
  }

  if (raw.define !== undefined) {
    if (!isPlainObject(raw.define) || Object.keys(raw.define).length > 0) {
      result.define = toPlainValue(raw.define);
    }
  }

  if (raw.format !== undefined) {
    if (isPlainObject(raw.format)) {
      const format: Record<string, unknown> = {};
      for (const key of ["enable", "lineLength", "fast"] as const) {
        const val = raw.format[key];
        if (val !== undefined) {
          format[key] = toPlainValue(val);
        }
      }
      if (Object.keys(format).length > 0) {
        result.format = format;
      }
    } else {
      result.format = toPlainValue(raw.format);
    }
  }

  return result;
}

export function wrapInitializationOptions(cfg: DmlspConfig): {
  dmlsp: DmlspConfig;
} {
  return { dmlsp: cfg };
}
