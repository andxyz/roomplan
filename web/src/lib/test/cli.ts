import { spawnSync } from 'node:child_process';
import type { Plan } from '../plan.ts';

export const bin = '../bin/roomplan';

export function validate(toml: string): { plan: Plan; problems: string[] } {
	const { stdout, stderr } = spawnSync(bin, ['validate', '-', '--format', 'json'], { input: toml, encoding: 'utf8' });
	if (!stdout) throw new Error(stderr || 'bin/roomplan gave no answer. Run "mise run build".');
	return JSON.parse(stdout) as { plan: Plan; problems: string[] };
}
