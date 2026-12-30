import { expect, test } from 'vitest';
import { repeatText, roomCount, roommates, verdict, type Repeat, type SolvedHotel } from './rooms.ts';

const hotel = (repeats: number, ...rooms: [size: number, ...students: string[]][]): SolvedHotel => ({
	name: 'First hotel',
	rooms: rooms.map(([size, ...students], i) => ({ position: i + 1, size, students })),
	repeats: Array<Repeat>(repeats).fill({ students: ['Avery', 'Blake'], times_before: 1 })
});

test.each([
	[[0, 0], 'Everyone gets new roommates at every hotel.'],
	[[0, 1], '1 pair shares a room again. This was the best mix found.'],
	[[1, 2], '3 pairs share a room again. This was the best mix found.']
])('the verdict for %j repeated pairs', (repeats, want) => {
	expect(verdict(repeats.map((n) => hotel(n)))).toBe(want);
});

test('the count of rooms names the empty beds', () => {
	expect(roomCount(hotel(0, [1, 'Avery']))).toBe('1 room');
	expect(roomCount(hotel(0, [2, 'Avery'], [2, 'Blake', 'Casey']))).toBe('2 rooms, 1 empty bed');
	expect(roomCount(hotel(0, [2], [2, 'Blake', 'Casey']))).toBe('2 rooms, 2 empty beds');
});

test('a repeated pair says how many times', () => {
	expect(repeatText({ students: ['Avery', 'Blake'], times_before: 1 })).toBe('Avery and Blake share again');
	expect(repeatText({ students: ['Avery', 'Blake'], times_before: 2 })).toBe(
		'Avery and Blake share again (2 times before)'
	);
});

test('the roommates of a student', () => {
	const rooms = hotel(0, [3, 'Avery', 'Blake', 'Casey'], [2, 'Devon']);
	expect(roommates(rooms, 'Blake')).toBe('Avery, Casey');
	expect(roommates(rooms, 'Devon')).toBe('Room to themselves');
	expect(roommates(rooms, 'Emery')).toBe('Not at this hotel');
});
