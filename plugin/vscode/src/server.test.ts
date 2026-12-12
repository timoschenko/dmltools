// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

import * as assert from "node:assert/strict";
import * as fs from "node:fs";
import * as os from "node:os";
import * as path from "node:path";
import { describe, it } from "node:test";
import {
  ClientLifecycleController,
  ManagedLanguageClient,
} from "./lifecycle.js";
import {
  binaryFilename,
  buildDmlspSettings,
  ensureExecutable,
  findExecutableOnPath,
  resolvePlatformKey,
  resolveServerBinary,
  wrapInitializationOptions,
} from "./server.js";

describe("resolvePlatformKey", () => {
  it("maps all 5 supported platform/architecture pairs", () => {
    assert.equal(resolvePlatformKey("linux", "x64"), "linux-x64");
    assert.equal(resolvePlatformKey("linux", "arm64"), "linux-arm64");
    assert.equal(resolvePlatformKey("darwin", "x64"), "darwin-x64");
    assert.equal(resolvePlatformKey("darwin", "arm64"), "darwin-arm64");
    assert.equal(resolvePlatformKey("win32", "x64"), "win32-x64");
  });

  it("returns undefined for unsupported combinations", () => {
    assert.equal(resolvePlatformKey("win32", "arm64"), undefined);
    assert.equal(resolvePlatformKey("linux", "ia32"), undefined);
    assert.equal(resolvePlatformKey("freebsd", "x64"), undefined);
  });
});

describe("binaryFilename", () => {
  it("appends .exe on Windows only", () => {
    assert.equal(binaryFilename("win32"), "dmlsp.exe");
    assert.equal(binaryFilename("linux"), "dmlsp");
    assert.equal(binaryFilename("darwin"), "dmlsp");
  });
});

describe("resolveServerBinary", () => {
  const extPath = "/ext/dml";

  it("prefers explicit configuredPath over bundled and PATH", () => {
    const bundled = path.join(extPath, "bin", "linux-x64", "dmlsp");
    const res = resolveServerBinary({
      configuredPath: "  /custom/dmlsp  ",
      extensionPath: extPath,
      platform: "linux",
      arch: "x64",
      envPath: "/usr/local/bin",
      existsSync: (p) => p === bundled || p === path.join("/usr/local/bin", "dmlsp"),
    });
    assert.deepEqual(res, { command: "/custom/dmlsp", source: "configured" });
  });

  it("prefers bundled binary over PATH when configuredPath is empty", () => {
    const bundled = path.join(extPath, "bin", "darwin-arm64", "dmlsp");
    const res = resolveServerBinary({
      configuredPath: "",
      extensionPath: extPath,
      platform: "darwin",
      arch: "arm64",
      envPath: "/usr/local/bin",
      existsSync: (p) => p === bundled || p === path.join("/usr/local/bin", "dmlsp"),
    });
    assert.deepEqual(res, { command: bundled, source: "bundled" });
  });

  it("falls back to PATH when bundled binary is absent (win32)", () => {
    const pathBin = path.win32.join("C:\\Program Files\\dmltools", "dmlsp.exe");
    const res = resolveServerBinary({
      extensionPath: "C:\\ext\\dml",
      platform: "win32",
      arch: "x64",
      envPath: 'C:\\empty;"C:\\Program Files\\dmltools"',
      existsSync: (p) => p === pathBin,
    });
    assert.deepEqual(res, { command: pathBin, source: "path" });
  });

  it("throws an informative error when no binary is found", () => {
    assert.throws(
      () =>
        resolveServerBinary({
          extensionPath: extPath,
          platform: "linux",
          arch: "x64",
          envPath: "/usr/bin",
          existsSync: () => false,
        }),
      /Unable to locate dmlsp.*dml\.server\.path/,
    );
  });
});

describe("dmlsp settings building", () => {
  it("preserves schema-defined sections and strips unknown format keys", () => {
    const cfg = buildDmlspSettings({
      include: { "*": ["/simics/dml"] },
      define: { "pci*": { lanes: 16, legacy: null } },
      format: { enable: true, lineLength: 99, fast: false, extra: "ignored" },
    });

    assert.deepEqual(cfg, {
      include: { "*": ["/simics/dml"] },
      define: { "pci*": { lanes: 16, legacy: null } },
      format: { enable: true, lineLength: 99, fast: false },
    });
    assert.deepEqual(wrapInitializationOptions(cfg), { dmlsp: cfg });
  });

  it("omits empty include and define sections", () => {
    const cfg = buildDmlspSettings({
      include: {},
      define: {},
      format: { enable: false },
    });
    assert.deepEqual(cfg, { format: { enable: false } });
  });

  it("forwards malformed settings to dmlsp so server-side atomic validation rejects them", () => {
    const cfg = buildDmlspSettings({
      include: { "*": "/simics/dml", bad: 123 },
      define: { "pci*": { skip: { nested: true } } },
      format: { enable: "yes", lineLength: "99" },
    });

    assert.deepEqual(cfg, {
      include: { "*": "/simics/dml", bad: 123 },
      define: { "pci*": { skip: { nested: true } } },
      format: { enable: "yes", lineLength: "99" },
    });
  });

  it("forwards non-object include, define, and format sections intact", () => {
    const cfg = buildDmlspSettings({
      include: ["not-an-object"],
      define: "invalid",
      format: 42,
    });

    assert.deepEqual(cfg, {
      include: ["not-an-object"],
      define: "invalid",
      format: 42,
    });
  });
});

describe("ensureExecutable (filesystem)", () => {
  it("grants executable permissions when file lacks X_OK on POSIX", () => {
    const tmp = fs.mkdtempSync(path.join(os.tmpdir(), "dmlsp-chmod-test-"));
    try {
      const fileNoExec = path.join(tmp, "dmlsp-0644");
      fs.writeFileSync(fileNoExec, "#!/bin/sh\n", { mode: 0o644 });

      const fileOtherOnly = path.join(tmp, "dmlsp-0641");
      fs.writeFileSync(fileOtherOnly, "#!/bin/sh\n", { mode: 0o641 });

      ensureExecutable(fileNoExec);
      ensureExecutable(fileOtherOnly);
      ensureExecutable(path.join(tmp, "missing-dmlsp"));

      if (process.platform !== "win32") {
        assert.doesNotThrow(() => fs.accessSync(fileNoExec, fs.constants.X_OK));
        assert.doesNotThrow(() =>
          fs.accessSync(fileOtherOnly, fs.constants.X_OK),
        );
      }
    } finally {
      fs.rmSync(tmp, { recursive: true, force: true });
    }
  });
});

describe("manifest and TextMate grammar", () => {
  it("registers a valid source.dml grammar covering comments, strings, and C blocks", () => {
    const pluginRoot = path.resolve(__dirname, "..");
    const pkg = JSON.parse(
      fs.readFileSync(path.join(pluginRoot, "package.json"), "utf8"),
    ) as {
      contributes: {
        grammars?: Array<{
          language: string;
          scopeName: string;
          path: string;
        }>;
      };
    };

    const grammarEntry = pkg.contributes.grammars?.find(
      (g) => g.language === "dml" && g.scopeName === "source.dml",
    );
    assert.ok(grammarEntry, "expected dml grammar contribution in package.json");

    const grammarPath = path.resolve(pluginRoot, grammarEntry.path);
    const grammar = JSON.parse(fs.readFileSync(grammarPath, "utf8")) as {
      scopeName: string;
      patterns: Array<{ include: string }>;
      repository: Record<string, unknown>;
    };

    assert.equal(grammar.scopeName, "source.dml");
    assert.deepEqual(
      grammar.patterns.map((p) => p.include),
      ["#comments", "#strings", "#c-block"],
    );
    assert.ok("comments" in grammar.repository);
    assert.ok("strings" in grammar.repository);
    assert.ok("c-block" in grammar.repository);
  });
});

describe("findExecutableOnPath (filesystem)", () => {
  it("skips directories and non-executable files on PATH", () => {
    const tmp = fs.mkdtempSync(path.join(os.tmpdir(), "dmlsp-path-test-"));
    try {
      const dirWithSubdir = path.join(tmp, "dir1");
      const dirWithNonExec = path.join(tmp, "dir2");
      const dirWithExec = path.join(tmp, "dir3");
      fs.mkdirSync(path.join(dirWithSubdir, "dmlsp"), { recursive: true });
      fs.mkdirSync(dirWithNonExec, { recursive: true });
      fs.mkdirSync(dirWithExec, { recursive: true });

      const nonExecFile = path.join(dirWithNonExec, "dmlsp");
      fs.writeFileSync(nonExecFile, "#!/bin/sh\n", { mode: 0o644 });

      const execFile = path.join(dirWithExec, "dmlsp");
      fs.writeFileSync(execFile, "#!/bin/sh\n", { mode: 0o755 });

      const envPath = [dirWithSubdir, dirWithNonExec, dirWithExec].join(
        path.delimiter,
      );
      const found = findExecutableOnPath("dmlsp", envPath);
      if (process.platform === "win32") {
        assert.equal(found, nonExecFile);
      } else {
        assert.equal(found, execFile);
      }
    } finally {
      fs.rmSync(tmp, { recursive: true, force: true });
    }
  });
});

interface FakeClientRecord {
  id: number;
  starts: number;
  stops: number;
  notifications: Array<{ method: string; params: unknown }>;
}

describe("ClientLifecycleController", () => {
  it("clears failed start so notify is a no-op and restart can recover", async () => {
    let attempt = 0;
    const records: FakeClientRecord[] = [];
    const errors: Array<{ action: string; err: unknown }> = [];

    const controller = new ClientLifecycleController<ManagedLanguageClient>({
      createClient: () => {
        attempt += 1;
        const rec: FakeClientRecord = {
          id: attempt,
          starts: 0,
          stops: 0,
          notifications: [],
        };
        records.push(rec);
        return {
          async start() {
            rec.starts += 1;
            if (rec.id === 1) {
              throw new Error("spawn ENOENT");
            }
          },
          async stop() {
            rec.stops += 1;
          },
          async sendNotification(method: string, params?: unknown) {
            rec.notifications.push({ method, params });
          },
        };
      },
      onError: (action, err) => errors.push({ action, err }),
    });

    await assert.rejects(() => controller.start(), /spawn ENOENT/);
    assert.equal(controller.isRunning(), false);
    assert.equal(records[0].stops, 1);

    await controller.notifyConfiguration({ dmlsp: {} });
    assert.equal(records[0].notifications.length, 0);
    assert.equal(errors.length, 0);

    await controller.restart();
    assert.equal(controller.isRunning(), true);
    assert.equal(records.length, 2);
    assert.equal(records[1].starts, 1);
    assert.equal(records[1].stops, 0);
  });

  it("serializes overlapping restart calls without leaking clients", async () => {
    let nextId = 0;
    const records: FakeClientRecord[] = [];

    const controller = new ClientLifecycleController<ManagedLanguageClient>({
      createClient: () => {
        nextId += 1;
        const rec: FakeClientRecord = {
          id: nextId,
          starts: 0,
          stops: 0,
          notifications: [],
        };
        records.push(rec);
        return {
          async start() {
            rec.starts += 1;
            await new Promise((r) => setTimeout(r, 15));
          },
          async stop() {
            await new Promise((r) => setTimeout(r, 10));
            rec.stops += 1;
          },
          async sendNotification(method: string, params?: unknown) {
            rec.notifications.push({ method, params });
          },
        };
      },
    });

    await Promise.all([
      controller.start(),
      controller.restart(),
      controller.restart(),
    ]);

    assert.equal(controller.isRunning(), true);
    assert.equal(records.length, 3);
    assert.equal(records[0].stops, 1);
    assert.equal(records[1].stops, 1);
    assert.equal(records[2].stops, 0);
  });

  it("catches sendNotification rejections via onError", async () => {
    const errors: Array<{ action: string; err: unknown }> = [];
    const controller = new ClientLifecycleController<ManagedLanguageClient>({
      createClient: () => ({
        async start() {},
        async stop() {},
        async sendNotification() {
          throw new Error("connection closed");
        },
      }),
      onError: (action, err) => errors.push({ action, err }),
    });

    await controller.start();
    await controller.notifyConfiguration({ dmlsp: {} });

    assert.equal(errors.length, 1);
    assert.equal(errors[0].action, "notify");
    assert.match(String(errors[0].err), /connection closed/);
  });

  it("waits for in-flight start when stop is called", async () => {
    let releaseStart!: () => void;
    const startGate = new Promise<void>((resolve) => {
      releaseStart = resolve;
    });
    let started = false;
    let stopped = false;

    const controller = new ClientLifecycleController<ManagedLanguageClient>({
      createClient: () => ({
        async start() {
          await startGate;
          started = true;
        },
        async stop() {
          stopped = true;
        },
        async sendNotification() {},
      }),
    });

    const startPromise = controller.start();
    const stopPromise = controller.stop();
    releaseStart();
    await Promise.all([startPromise, stopPromise]);

    assert.equal(started, true);
    assert.equal(stopped, true);
    assert.equal(controller.isRunning(), false);
  });
});
