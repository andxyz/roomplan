import { plural } from './plan.ts';

export type Room = { position: number; size: number; students: string[] };
export type Repeat = { students: [string, string]; times_before: number };
export type SolvedHotel = { name: string; rooms: Room[]; repeats: Repeat[] };
export type Outcome = { seed: string; saved: boolean; hotels: SolvedHotel[] };
export type Action = 'show' | 'reshuffle' | 'save';

export function verdict(hotels: SolvedHotel[]): string {
	const pairs = hotels.reduce((sum, hotel) => sum + hotel.repeats.length, 0);
	if (!pairs) return 'Everyone gets new roommates at every hotel.';
	return `${plural(pairs, 'pair')} ${pairs === 1 ? 'shares' : 'share'} a room again. This was the best mix found.`;
}

export function roomCount({ rooms }: SolvedHotel): string {
	const empty = rooms.reduce((sum, room) => sum + room.size - room.students.length, 0);
	return plural(rooms.length, 'room') + (empty ? `, ${plural(empty, 'empty bed')}` : '');
}

export function repeatText({ students, times_before }: Repeat): string {
	return `${students.join(' and ')} share again${times_before > 1 ? ` (${times_before} times before)` : ''}`;
}

export const roomOf = (hotel: SolvedHotel, name: string) => hotel.rooms.find((room) => room.students.includes(name));

export function roommates(hotel: SolvedHotel, name: string): string {
	const room = roomOf(hotel, name);
	if (!room) return 'Not at this hotel';
	return room.students.filter((student) => student !== name).join(', ') || 'Room to themselves';
}
