export type RoomSize = { size: number; count: number };

export type Hotel = {
	name: string;
	stayed?: boolean;
	outcome?: string[][];
	rooms: RoomSize[];
};

export type Plan = {
	schema: number;
	draft?: boolean;
	name: string;
	month: string;
	seed: string;
	students: string[];
	saved_as?: { month: string; name: string };
	hotels: Hotel[];
};

export const cleanName = (name: string) => name.trim().split(/\s+/).join(' ');

// The same as plan.NameKey in Go, which maps each character alone: `İ` is `i`, and `Σ` is always `σ`.
export const nameKey = (name: string) => [...cleanName(name)].map((c) => [...c.toLowerCase()][0]).join('');

export function repeatedKeys(names: string[]): Set<string> {
	const keys = names.map(nameKey).filter(Boolean);
	return new Set(keys.filter((key, i) => keys.indexOf(key) !== i));
}

export const bedsIn = (hotel: Hotel) => hotel.rooms.reduce((sum, { size, count }) => sum + size * count, 0);

export const roomSizes = (hotel: Hotel) =>
	hotel.rooms.flatMap(({ size, count }) => Array<number>(Math.max(0, count)).fill(size));

// The same as Hotel.HasOutcome in Go: one list for each room, and no list is longer than its room.
export function hasOutcome({ outcome = [], ...hotel }: Hotel): boolean {
	const sizes = roomSizes(hotel);
	return outcome.length > 0 && outcome.length === sizes.length && outcome.every((names, i) => names.length <= sizes[i]);
}

export function bedStatus(hotel: Hotel, students: number): string {
	const beds = bedsIn(hotel);
	if (!students) return plural(beds, 'bed');
	const spare = beds - students;
	const rest = spare < 0 ? `${-spare} more needed` : spare > 0 ? `${spare} spare` : 'none spare';
	return `${plural(beds, 'bed')} for ${plural(students, 'student')}, ${rest}`;
}

export const plural = (n: number, word: string) => `${n} ${word}${n === 1 ? '' : 's'}`;

export function newSeed(): string {
	const alphabet = '0123456789abcdefghjkmnpqrstvwxyz'; // as plan.NewSeed: no i, l, o or u
	return Array.from(crypto.getRandomValues(new Uint8Array(6)), (byte) => alphabet[byte % alphabet.length]).join('');
}

export function newPlan(): Plan {
	const now = new Date();
	const month = `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`;
	return { schema: 1, name: '', month, seed: newSeed(), students: [], hotels: [] };
}

export const fileName = (plan: Plan) => `${plan.month}-roomplan_${plan.seed}.toml`;

// The same text as plan.Save in internal/plan/plan.go.
export function toTOML(plan: Plan): string {
	const lines = [
		'# roomplan plan file. Edit the students and the rooms, then run: roomplan solve <file>',
		`schema = ${plan.schema}`,
		...(plan.draft ? ['draft = true'] : []),
		`name = ${quote(plan.name)}`,
		`month = ${quote(plan.month)}`,
		`seed = ${quote(plan.seed)}`,
		'students = [',
		...plan.students.map((name) => `  ${quote(name)},`),
		']'
	];
	if (plan.saved_as) {
		lines.push('', '[saved_as]', `month = ${quote(plan.saved_as.month)}`, `name = ${quote(plan.saved_as.name)}`);
	}
	for (const hotel of plan.hotels) {
		lines.push('', '[[hotels]]', `name = ${quote(hotel.name)}`);
		if (hotel.stayed) lines.push('stayed = true');
		if (hotel.outcome?.length) {
			lines.push('outcome = [', ...hotel.outcome.map((room) => `  [${room.map(quote).join(', ')}],`), ']');
		}
		for (const { size, count } of hotel.rooms) {
			lines.push('', '[[hotels.rooms]]', `size = ${size}`, `count = ${count}`);
		}
	}
	return lines.join('\n') + '\n';
}

const quote = (text: string) => JSON.stringify(cleanName(text)).replaceAll('\x7f', '\\u007f');
