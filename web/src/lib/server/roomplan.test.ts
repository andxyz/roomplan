import { execFileSync } from 'node:child_process';
import { existsSync, mkdtempSync, readFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { beforeEach, describe, expect, test } from 'vitest';
import { nameKey, toTOML, type Plan } from '../plan.ts';
import { checkEnvironment, read, RoomplanError, solve, version } from './roomplan.ts';

const testdata = resolve('../testdata');
const file = (name: string) => readFileSync(join(testdata, name), 'utf8');
const example = async () => (await read(file('example.toml'))).plan;

beforeEach(() => {
	process.env.ROOMPLAN_BIN = resolve('../bin/roomplan');
	process.env.ROOMPLAN_DB = join(mkdtempSync(join(tmpdir(), 'roomplan-')), 'roomplan.db');
});

describe('toTOML', () => {
	test.each(['example.toml', 'example-rooms.toml', 'example-stayed.toml'])(
		'writes %s as the CLI does',
		async (name) => {
			const { plan, problems } = await read(file(name));
			expect(problems).toEqual([]);
			expect(toTOML(plan)).toBe(file(name));
		}
	);

	test('keeps each character of a name', async () => {
		const plan = await example();
		plan.students = [`Zoë "Zed" O'Neil`, 'Back\\slash', 'Bell\x07\x7f', '🏨 Łukasz'];
		plan.name = 'A "quoted" \\ trip';
		expect((await read(toTOML(plan))).plan).toEqual(plan);
	});

	test('writes a draft with nothing in it', async () => {
		const draft: Plan = {
			schema: 1,
			draft: true,
			name: '',
			month: '2027-01',
			seed: 'k7m2xq',
			students: [],
			hotels: []
		};
		const { plan, problems } = await read(toTOML(draft));
		expect(plan).toEqual(draft);
		expect(problems).toEqual(['the trip has no name', 'the plan has no students', 'the plan has no hotels']);
	});
});

test.each([
	['Zoë', ' ZOË '],
	['İpek', 'ipek'],
	['Σωτήρης', 'ΣΩΤΉΡΗΣ'],
	['Mary  Ann', 'mary ann'],
	['Straße', 'Strasse'],
	['Odysseus Σ', 'odysseus ς']
])('nameKey compares %s and %s as the CLI does', async (a, b) => {
	const { problems } = await read(toTOML({ ...(await example()), students: [a, b] }));
	expect(nameKey(a) === nameKey(b)).toBe(problems.some((p) => p.includes('more than once')));
});

describe('read', () => {
	test('gives the plan and its problems', async () => {
		const plan = await example();
		plan.students.push('Avery');
		const answer = await read(toTOML(plan));
		expect(answer.plan.students).toHaveLength(22);
		expect(answer.problems[0]).toBe('student "Avery" is in the list more than once');
	});

	test('gives the message of the CLI for a file that it cannot read', async () => {
		await expect(read('schema = 1\nname = Winter\n')).rejects.toSatisfy(
			(error) => error instanceof RoomplanError && error.lines[0].startsWith('toml: line 2')
		);
	});
});

describe('solve', () => {
	test('gives the rooms of the CLI and makes no history store', async () => {
		const outcome = await solve(await example());
		const { plan } = await read(file('example-rooms.toml'));
		expect(outcome.hotels.map((h) => h.rooms.map((r) => r.students))).toEqual(plan.hotels.map((h) => h.outcome));
		expect(outcome.saved).toBe(false);
		expect(existsSync(process.env.ROOMPLAN_DB!)).toBe(false);
	});

	test('reshuffles with a new seed', async () => {
		const outcome = await solve(await example(), 'reshuffle');
		expect(outcome.seed).toMatch(/^[a-z0-9]{6}$/);
		expect(outcome.seed).not.toBe('k7m2xq');
	});

	test('saves to the history store', async () => {
		expect((await solve(await example(), 'save')).saved).toBe(true);
		expect((await solve(await example())).saved).toBe(true);
		const list = execFileSync(process.env.ROOMPLAN_BIN!, ['history', 'list', '--db', process.env.ROOMPLAN_DB!], {
			encoding: 'utf8'
		});
		expect(list).toContain('Winter trip');
	});

	test('gives the messages of the CLI, without its notes', async () => {
		const plan = await example();
		plan.hotels[2].rooms[0].count = 6;
		await expect(solve(plan)).rejects.toMatchObject({ lines: ['hotel "Third hotel" has 18 beds for 21 students'] });
	});
});

test('a missing program or variable has a clear message', async () => {
	expect(await version()).toMatch(/^roomplan /);
	process.env.ROOMPLAN_BIN = '/no/such/program';
	await expect(version()).rejects.toThrow('The roomplan program is missing. Run "mise run build".');
	delete process.env.ROOMPLAN_BIN;
	expect(checkEnvironment).toThrow('Set ROOMPLAN_BIN.');
});
