// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

export interface ManagedLanguageClient {
  start(): Promise<void>;
  stop(): Promise<void>;
  sendNotification(method: string, params?: unknown): Promise<void>;
}

export interface ClientLifecycleOptions<TClient extends ManagedLanguageClient> {
  createClient: () => TClient;
  onError?: (action: string, err: unknown) => void;
}

export class ClientLifecycleController<TClient extends ManagedLanguageClient> {
  private client: TClient | undefined;
  private queue: Promise<void> = Promise.resolve();
  private readonly createClient: () => TClient;
  private readonly onError?: (action: string, err: unknown) => void;

  constructor(options: ClientLifecycleOptions<TClient>) {
    this.createClient = options.createClient;
    this.onError = options.onError;
  }

  isRunning(): boolean {
    return this.client !== undefined;
  }

  start(): Promise<void> {
    return this.enqueue(async () => {
      if (this.client) {
        return;
      }
      await this.startInternal();
    });
  }

  restart(): Promise<void> {
    return this.enqueue(async () => {
      await this.stopInternal();
      await this.startInternal();
    });
  }

  stop(): Promise<void> {
    return this.enqueue(async () => {
      await this.stopInternal();
    });
  }

  notifyConfiguration(settings: unknown): Promise<void> {
    return this.enqueue(async () => {
      if (!this.client) {
        return;
      }
      try {
        await this.client.sendNotification("workspace/didChangeConfiguration", {
          settings,
        });
      } catch (err) {
        this.onError?.("notify", err);
      }
    });
  }

  private enqueue<R>(fn: () => Promise<R>): Promise<R> {
    const run = this.queue.then(fn, fn);
    this.queue = run.then(
      () => undefined,
      () => undefined,
    );
    return run;
  }

  private async startInternal(): Promise<void> {
    const nextClient = this.createClient();
    try {
      await nextClient.start();
    } catch (err) {
      await nextClient.stop().catch(() => undefined);
      this.client = undefined;
      throw err;
    }
    this.client = nextClient;
  }

  private async stopInternal(): Promise<void> {
    const previous = this.client;
    this.client = undefined;
    if (!previous) {
      return;
    }
    try {
      await previous.stop();
    } catch (err) {
      this.onError?.("stop", err);
    }
  }
}
