import { spawn } from 'node:child_process';
import { mkdtempSync, rmSync } from 'node:fs';
import { createServer, type AddressInfo } from 'node:net';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { test as base } from '@playwright/test';

export { expect } from '@playwright/test';

export const bin = resolve('../bin/roomplan');

type App = { url: string; db: string };

// Each worker has its own server, and each test starts without a history store.
export const test = base.extend<{ db: string }, { app: App }>({
	app: [
		// eslint-disable-next-line no-empty-pattern
		async ({}, use) => {
			const dir = mkdtempSync(join(tmpdir(), 'roomplan-'));
			const db = join(dir, 'roomplan.db');
			const port = await freePort();
			const server = spawn(process.execPath, ['start.ts'], {
				env: { ...process.env, HOST: '127.0.0.1', PORT: String(port), ROOMPLAN_BIN: bin, ROOMPLAN_DB: db },
				stdio: ['ignore', 'pipe', 'inherit']
			});
			await new Promise((listening) => server.stdout.once('data', listening));
			await use({ url: `http://127.0.0.1:${port}`, db });
			server.kill();
			rmSync(dir, { recursive: true });
		},
		{ scope: 'worker' }
	],
	baseURL: ({ app }, use) => use(app.url),
	db: [
		async ({ app }, use) => {
			rmSync(app.db, { force: true });
			await use(app.db);
		},
		{ auto: true }
	]
});

function freePort(): Promise<number> {
	return new Promise((found) => {
		const probe = createServer().listen(0, '127.0.0.1', () => {
			const { port } = probe.address() as AddressInfo;
			probe.close(() => found(port));
		});
	});
}
