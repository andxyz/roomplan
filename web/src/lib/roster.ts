import type { Hotel } from './plan.ts';

// The same rules as internal/roster/roster.go.

export function readText(bytes: ArrayBuffer): string {
	try {
		return new TextDecoder('utf-8', { fatal: true }).decode(bytes); // this also removes a byte order mark
	} catch {
		throw new Error('This file is not UTF-8 text. In Excel, save it as CSV UTF-8.');
	}
}

export function readStudents(text: string, file: string): string[] {
	if (/\.csv$/i.test(file)) return readColumns(text, ['name']).map(([name]) => name);
	return text
		.split('\n')
		.map((line) => line.trim())
		.filter((line) => line && !line.startsWith('#'));
}

export function readHotels(text: string): Hotel[] {
	const hotels: Hotel[] = [];
	for (const [name, size, count] of readColumns(text, ['hotel', 'room_size', 'room_count'])) {
		if (!/^\d+$/.test(size) || !/^\d+$/.test(count)) {
			throw new Error(`${name}: room_size “${size}” and room_count “${count}” must be whole numbers.`);
		}
		let hotel = hotels.find((h) => h.name === name);
		if (!hotel) hotels.push((hotel = { name, rooms: [] }));
		hotel.rooms.push({ size: Number(size), count: Number(count) });
	}
	return hotels;
}

function readColumns(text: string, columns: string[]): string[][] {
	const [titles, ...rows] = parseCSV(text);
	if (!titles) throw new Error('The file is empty.');
	const index = columns.map((column) => titles.findIndex((title) => title.trim().toLowerCase() === column));
	const missing = columns.filter((_, i) => index[i] < 0);
	if (missing.length) throw new Error(`The first row of the file needs a column called ${missing.join(', ')}.`);
	return rows.map((row) => index.map((i) => row[i].trim())).filter((row) => row.join('') !== '');
}

function parseCSV(text: string): string[][] {
	const rows: string[][] = [];
	let row: string[] = [];
	const field = /(?:"((?:[^"]|"")*)"|([^",\n]*))(,|\n|$)/y; // one field and the character that ends it
	text = text.replaceAll('\r\n', '\n');
	while (field.lastIndex < text.length || row.length) {
		const match = field.exec(text);
		if (!match) throw new Error(`Row ${rows.length + 1} of the file has a quote mark (") in the wrong place.`);
		const [, quoted, plain, end] = match;
		row.push(quoted?.replaceAll('""', '"') ?? plain);
		if (end === ',') continue;
		if (row.length > 1 || row[0] || quoted !== undefined) rows.push(row); // not an empty line
		row = [];
		if (!end) break;
	}
	const wrong = rows.findIndex((r) => r.length !== rows[0].length);
	if (wrong > 0) {
		throw new Error(`Row ${wrong + 1} of the file has ${rows[wrong].length} columns, but row 1 has ${rows[0].length}.`);
	}
	return rows;
}
