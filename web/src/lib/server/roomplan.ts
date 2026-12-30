import { execFile } from 'node:child_process';
import { toTOML, type Plan } from '../plan.ts';

export type Room = { position: number; size: number; students: string[] };
export type Repeat = { students: [string, string]; times_before: number };
export type SolvedHotel = { name: string; rooms: Room[]; repeats: Repeat[] };
export type Outcome = { seed: string; saved: boolean; hotels: SolvedHotel[] };
export type Action = 'show' | 'reshuffle' | 'save';

export class RoomplanError extends Error {
	constructor(readonly lines: string[]) {
		super(lines.join('\n'));
	}
}

export function checkEnvironment() {
	const missing = ['ROOMPLAN_BIN', 'ROOMPLAN_DB'].filter((name) => !process.env[name]);
	if (missing.length) {
		throw new Error(`Set ${missing.join(' and ')}. "mise run web_dev" does this. See "Web app" in docs/usage.md.`);
	}
}

export async function version(): Promise<string> {
	return (await run(['version'])).stdout.trim();
}

export async function read(toml: string): Promise<{ plan: Plan; problems: string[] }> {
	const { stdout, error } = await run(['validate', '-', '--format', 'json'], toml);
	if (!stdout) throw error ?? new RoomplanError(['roomplan validate gave no answer']);
	return JSON.parse(stdout) as { plan: Plan; problems: string[] }; // a plan with problems has JSON and an error
}

const flags: Record<Action, string[]> = { show: [], reshuffle: ['--reroll'], save: ['--save'] };

export async function solve(plan: Plan, action: Action = 'show'): Promise<Outcome> {
	const db = process.env.ROOMPLAN_DB ?? '';
	const { stdout, error } = await run(['solve', '-', '--format', 'json', '--db', db, ...flags[action]], toTOML(plan));
	if (error) throw error;
	return JSON.parse(stdout) as Outcome;
}

function run(args: string[], input = ''): Promise<{ stdout: string; error?: RoomplanError }> {
	return new Promise((resolve, reject) => {
		const options = { maxBuffer: 64 * 1024 * 1024, timeout: 60_000 };
		const child = execFile(process.env.ROOMPLAN_BIN ?? '', args, options, (error, stdout, stderr) => {
			if (!error) resolve({ stdout });
			else if (error.code === 'ENOENT') {
				reject(new RoomplanError(['The roomplan program is missing. Run "mise run build".']));
			} else if (typeof error.code === 'number') resolve({ stdout, error: new RoomplanError(messages(stderr)) });
			else reject(new RoomplanError(['The roomplan program did not finish.']));
		});
		child.stdin?.on('error', () => {}); // the program can stop before it reads all of its input
		child.stdin?.end(input);
	});
}

function messages(stderr: string): string[] {
	const text = stderr.slice(stderr.indexOf('Error: ') + 'Error: '.length); // notes can come before the error
	return text
		.trim()
		.split('\n')
		.filter((line) => line !== 'standard input is not a valid plan file:');
}
