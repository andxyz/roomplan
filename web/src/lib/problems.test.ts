import { resolve } from 'node:path';
import { expect, test } from 'vitest';
import { toTOML, type Plan } from './plan.ts';
import { findProblems } from './problems.ts';
import { read } from './server/roomplan.ts';

process.env.ROOMPLAN_BIN = resolve('../bin/roomplan');

const plan = (change: (plan: Plan) => void = () => {}): Plan => {
	const valid: Plan = {
		schema: 1,
		name: 'Winter trip',
		month: '2027-01',
		seed: 'k7m2xq',
		students: ['Avery', 'Blake', 'Casey'],
		hotels: [
			{ name: 'First hotel', rooms: [{ size: 2, count: 2 }] },
			{ name: 'Second hotel', rooms: [{ size: 3, count: 1 }] }
		]
	};
	change(valid);
	return valid;
};

const stay = { stayed: true, outcome: [['Avery', 'Blake'], ['Casey']] };

const cases: [name: string, change: (plan: Plan) => void, texts: string[]][] = [
	['nothing', () => {}, []],
	['trip name', (p) => (p.name = '  '), ['Give the trip a name.']],
	['year', (p) => (p.month = '27-01'), ['Enter the year as four digits.']],
	['month', (p) => (p.month = '2027-13'), ['Choose the month.']],
	['month as a word', (p) => (p.month = 'May'), ['Enter the year as four digits.', 'Choose the month.']],
	['no students', (p) => (p.students = []), ['Add at least one student.']],
	['student without a name', (p) => (p.students[1] = ' '), ['Student 2 has no name.']],
	[
		'same student twice',
		(p) => (p.students = ['Avery', 'Blake', ' avery']),
		['Avery is in the list twice. Remove the extra, or add a last name if they are different students.']
	],
	[
		'same student three times',
		(p) => (p.students = ['Zoë', 'ZOË', 'zoë']),
		['Zoë is in the list 3 times. Remove the extra, or add a last name if they are different students.']
	],
	['no hotels', (p) => (p.hotels = []), ['Add at least one hotel.']],
	['hotel without a name', (p) => (p.hotels[1].name = ''), ['Hotel 2 needs a name.']],
	[
		'same hotel twice',
		(p) => (p.hotels[1].name = ' First  hotel'),
		['First hotel is listed more than once. Give each stay its own name.']
	],
	[
		'room size of 0',
		(p) => p.hotels[0].rooms.push({ size: 0, count: 1 }),
		['First hotel has a room size with a 0 in it. Fill it in or remove it.']
	],
	['one bed too few', (p) => (p.hotels[1].rooms[0].size = 2), ['Second hotel needs 1 more bed.']],
	['no rooms', (p) => (p.hotels[1].rooms = []), ['Second hotel needs 3 more beds.']],
	['stayed', (p) => Object.assign(p.hotels[0], stay), []],
	[
		'stayed with other students',
		(p) => {
			Object.assign(p.hotels[0], stay);
			p.students = ['Avery', 'Blake', 'Devon', 'Emery', 'Finley'];
			p.hotels[1].rooms[0].count = 2;
		},
		[]
	],
	[
		'stayed without rooms',
		(p) => (p.hotels[0].stayed = true),
		['First hotel is a finished stay, but its students do not fit its rooms.']
	],
	[
		'stayed in the wrong order',
		(p) => Object.assign(p.hotels[1], { stayed: true, outcome: [['Avery']] }),
		['Second hotel is a finished stay, but the hotel before it is not.']
	]
];

test.each(cases)('%s', async (_, change, texts) => {
	const changed = plan(change);
	expect(findProblems(changed).map((p) => p.text)).toEqual(texts);
	const { problems } = await read(toTOML(changed));
	expect(problems.length > 0, `problems of the CLI: ${problems.join('; ')}`).toBe(texts.length > 0);
});
