// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

import * as vscode from "vscode";
import {
  Executable,
  LanguageClient,
  LanguageClientOptions,
  ServerOptions,
} from "vscode-languageclient/node";
import { ClientLifecycleController } from "./lifecycle.js";
import {
  buildDmlspSettings,
  DmlspConfig,
  ensureExecutable,
  resolveServerBinary,
  wrapInitializationOptions,
} from "./server.js";

let controller: ClientLifecycleController<LanguageClient> | undefined;

function readDmlspConfig(): DmlspConfig {
  const cfg = vscode.workspace.getConfiguration("dmlsp");
  return buildDmlspSettings({
    include: cfg.get("include"),
    define: cfg.get("define"),
    format: {
      enable: cfg.get("format.enable"),
      lineLength: cfg.get("format.lineLength"),
      fast: cfg.get("format.fast"),
    },
  });
}

function readServerConfig(): { path: string; args: string[] } {
  const cfg = vscode.workspace.getConfiguration("dml");
  const serverPath = cfg.get<string>("server.path", "");
  const serverArgs = cfg.get<string[]>("server.args", []);
  return {
    path: typeof serverPath === "string" ? serverPath : "",
    args: Array.isArray(serverArgs)
      ? serverArgs.filter((a): a is string => typeof a === "string")
      : [],
  };
}

function createLanguageClient(
  context: vscode.ExtensionContext,
  outputChannel: vscode.OutputChannel,
): LanguageClient {
  const { path: configuredPath, args } = readServerConfig();
  const resolved = resolveServerBinary({
    configuredPath,
    extensionPath: context.extensionPath,
  });

  if (resolved.source === "bundled") {
    ensureExecutable(resolved.command);
  }

  outputChannel.appendLine(
    `Starting dmlsp (${resolved.source}): ${resolved.command}${args.length > 0 ? ` ${args.join(" ")}` : ""}`,
  );

  const runExecutable: Executable = {
    command: resolved.command,
    args,
    options: { env: process.env },
  };

  const serverOptions: ServerOptions = {
    run: runExecutable,
    debug: runExecutable,
  };

  const clientOptions: LanguageClientOptions = {
    documentSelector: [
      { scheme: "file", language: "dml" },
      { scheme: "untitled", language: "dml" },
    ],
    initializationOptions: wrapInitializationOptions(readDmlspConfig()),
    outputChannel,
    middleware: {
      workspace: {
        configuration: async (params, token, next) => {
          const needsFallback = params.items.some(
            (item) => item.section !== "dmlsp",
          );
          const fallback = needsFallback ? await next(params, token) : [];
          if (!Array.isArray(fallback)) {
            return fallback;
          }
          return params.items.map((item, idx) => {
            if (item.section === "dmlsp") {
              return readDmlspConfig();
            }
            return fallback[idx];
          });
        },
      },
    },
  };

  return new LanguageClient(
    "dml",
    "DML Language Server",
    serverOptions,
    clientOptions,
  );
}

export async function activate(
  context: vscode.ExtensionContext,
): Promise<void> {
  const outputChannel = vscode.window.createOutputChannel(
    "DML Language Server",
  );
  context.subscriptions.push(outputChannel);

  const lifecycle = new ClientLifecycleController<LanguageClient>({
    createClient: () => createLanguageClient(context, outputChannel),
    onError: (action, err) => {
      const msg = err instanceof Error ? err.message : String(err);
      outputChannel.appendLine(`dmlsp ${action} error: ${msg}`);
    },
  });
  controller = lifecycle;

  let autoStartAttempted = false;

  const ensureInitialStart = async (): Promise<void> => {
    if (autoStartAttempted) {
      return;
    }
    autoStartAttempted = true;
    try {
      await lifecycle.start();
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err);
      outputChannel.appendLine(`Failed to start dmlsp: ${msg}`);
      void vscode.window.showErrorMessage(
        `DML Language Server failed to start: ${msg}`,
      );
    }
  };

  context.subscriptions.push(
    vscode.commands.registerCommand("dml.restartServer", async () => {
      autoStartAttempted = true;
      try {
        await lifecycle.restart();
      } catch (err) {
        const msg = err instanceof Error ? err.message : String(err);
        outputChannel.appendLine(`Failed to restart dmlsp: ${msg}`);
        void vscode.window.showErrorMessage(
          `DML Language Server restart failed: ${msg}`,
        );
      }
    }),
  );

  context.subscriptions.push(
    vscode.workspace.onDidChangeConfiguration(async (event) => {
      if (event.affectsConfiguration("dml.server")) {
        autoStartAttempted = true;
        try {
          await lifecycle.restart();
        } catch (err) {
          const msg = err instanceof Error ? err.message : String(err);
          outputChannel.appendLine(`Failed to restart dmlsp: ${msg}`);
          void vscode.window.showErrorMessage(
            `DML Language Server restart failed: ${msg}`,
          );
        }
      } else if (event.affectsConfiguration("dmlsp")) {
        await lifecycle.notifyConfiguration(
          wrapInitializationOptions(readDmlspConfig()),
        );
      }
    }),
  );

  context.subscriptions.push(
    vscode.workspace.onDidOpenTextDocument((doc) => {
      if (!autoStartAttempted && doc.languageId === "dml") {
        void ensureInitialStart();
      }
    }),
  );

  if (vscode.workspace.textDocuments.some((doc) => doc.languageId === "dml")) {
    await ensureInitialStart();
  }
}

export async function deactivate(): Promise<void> {
  const active = controller;
  controller = undefined;
  if (active) {
    await active.stop();
  }
}
