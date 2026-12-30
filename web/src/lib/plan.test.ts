import { readFileSync } from 'node:fs';
import { describe, expect, test } from 'vitest';
import { nameKey, toTOML, type Plan } from './plan.ts';
import { validate } from './test/cli.ts';

const file = (name: string) => readFileSync(`../testdata/${name}`, 'utf8');
const example = () => validate(file('example.toml')).plan;

describe('toTOML', () => {
	test.each(['example.toml', 'example-rooms.toml', 'example-stayed.toml'])('writes %s as the CLI does', (name) => {
		const { plan, problems } = validate(file(name));
		expect(problems).toEqual([]);
		expect(toTOML(plan)).toBe(file(name));
	});

	test('keeps each character of a name', () => {
		const plan = example();
		plan.students = [`Zoë "Zed" O'Neil`, 'Back\\slash', 'Bell\x07\x7f', '🏨 Łukasz'];
		plan.name = 'A "quoted" \\ trip';
		expect(validate(toTOML(plan)).plan).toEqual(plan);
	});

	test('writes a draft with nothing in it', () => {
		const draft: Plan = {
			schema: 1,
			draft: true,
			name: '',
			month: '2027-01',
			seed: 'k7m2xq',
			students: [],
			hotels: []
		};
		const { plan, problems } = validate(toTOML(draft));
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
])('nameKey compares %s and %s as the CLI does', (a, b) => {
	const { problems } = validate(toTOML({ ...example(), students: [a, b] }));
	expect(nameKey(a) === nameKey(b)).toBe(problems.some((p) => p.includes('more than once')));
});
