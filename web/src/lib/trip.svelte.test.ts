import { beforeEach, describe, expect, test } from 'vitest';
import { bedStatus, nameKey, repeatedKeys, type Hotel } from './plan.ts';
import { Trip } from './trip.svelte.ts';

let trip: Trip;

beforeEach(() => {
	sessionStorage.clear();
	trip = new Trip();
});

test('a new trip has the current month and a seed', () => {
	expect(trip.plan.month).toMatch(/^\d{4}-(0[1-9]|1[0-2])$/);
	expect(trip.plan.seed).toMatch(/^[0-9a-hjkmnp-tv-z]{6}$/);
});

test('the copy of the tab brings the trip back', () => {
	trip.plan.name = 'Winter trip';
	trip.store();
	expect(new Trip().plan).toEqual(trip.plan);
});

describe('students', () => {
	test('a paste adds each line without the title of the column', () => {
		expect(trip.pasteStudents('Name\r\n Avery \r\n\r\nMary   Ann\n')).toBe(true);
		expect(trip.plan.students).toEqual(['Avery', 'Mary Ann']);
		expect(trip.note?.text).toBe('Added 2 names.');
	});

	test('a paste of one line goes to the input', () => {
		expect(trip.pasteStudents('Avery\n')).toBe(false);
		expect(trip.plan.students).toEqual([]);
	});

	test('undo brings the list back', () => {
		trip.plan.students = ['Avery', 'Blake'];
		trip.removeStudents();
		expect(trip.plan.students).toEqual([]);
		trip.undo();
		expect(trip.plan.students).toEqual(['Avery', 'Blake']);
		expect(trip.note).toBeNull();
	});

	test('undo goes away after another edit', () => {
		trip.pasteStudents('Avery\nBlake');
		trip.plan.students.push('Casey');
		expect(trip.note).toBeNull();
		trip.undo();
		expect(trip.plan.students).toEqual(['Avery', 'Blake', 'Casey']);
	});

	test('repeated names ignore case and spaces, and names without text', () => {
		const repeated = repeatedKeys(['Avery', ' AVERY', 'Mary Ann', 'mary  ann', 'Blake', '', ' ']);
		expect([...repeated]).toEqual([nameKey('Avery'), nameKey('Mary Ann')]);
	});
});

describe('hotels', () => {
	const hotel = (name: string, ...rooms: [count: number, size: number][]): Hotel => ({
		name,
		rooms: rooms.map(([count, size]) => ({ count, size }))
	});

	test.each([
		[hotel('First', [10, 2], [1, 1]), 21, '21 beds for 21 students, none spare'],
		[hotel('Second', [5, 2], [3, 3]), 22, '19 beds for 22 students, 3 more needed'],
		[hotel('Third', [8, 3]), 1, '24 beds for 1 student, 23 spare'],
		[hotel('Fourth', [1, 1]), 0, '1 bed'],
		[hotel('Fifth', [0, 2]), 2, '0 beds for 2 students, 2 more needed']
	])('the status of %j for %i students', (hotel, students, want) => {
		expect(bedStatus(hotel, students)).toBe(want);
	});

	test('a hotel moves, and undo brings a removed hotel back', () => {
		trip.plan.hotels = [hotel('First', [1, 2]), hotel('', [1, 2]), hotel('Third', [1, 2])];
		const names = () => trip.plan.hotels.map((h) => h.name);
		trip.moveHotel(2, 1);
		expect(names()).toEqual(['First', 'Third', '']);
		trip.removeHotel(2);
		expect(trip.note?.text).toBe('Removed hotel 3.');
		trip.undo();
		expect(names()).toEqual(['First', 'Third', '']);
	});
});
