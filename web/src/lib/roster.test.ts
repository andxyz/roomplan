import { execFileSync } from 'node:child_process';
import { expect, test } from 'vitest';
import { readHotels, readStudents, readText } from './roster.ts';
import { bin } from './test/cli.ts';

// The first cases are those of internal/roster/roster_test.go.

const bytes = (text: string) => new TextEncoder().encode(text).buffer;

test.each([
	[
		'text',
		'names.txt',
		'# Class 7B\r\nAvery Example\r\n\r\n  Zoë Example  \r\nBlake',
		['Avery Example', 'Zoë Example', 'Blake']
	],
	['csv from Excel', 'names.CSV', '\ufeffNAME\r\nAvery\r\nBlake\r\n', ['Avery', 'Blake']],
	[
		'csv with more columns',
		'names.csv',
		'class,Name ,notes\n7B,"Example, Avery","a ""note"""\n,,\n7C,Blake,\n',
		['Example, Avery', 'Blake']
	],
	['csv without a last line end', 'names.csv', 'class,name\n\n7B,Avery\n7C,Blake', ['Avery', 'Blake']],
	['csv with a line end in quotes', 'names.csv', 'name,notes\nAvery,"two\nlines"\n', ['Avery']]
])('students: %s', (_, file, text, want) => {
	expect(readStudents(readText(bytes(text)), file)).toEqual(want);
});

test('hotels: the rows of one hotel become one hotel', () => {
	expect(readHotels('room_count,hotel,room_size\n10,First hotel,2\n7,Second hotel,3\n1,First hotel,1\n')).toEqual([
		{
			name: 'First hotel',
			rooms: [
				{ size: 2, count: 10 },
				{ size: 1, count: 1 }
			]
		},
		{ name: 'Second hotel', rooms: [{ size: 3, count: 7 }] }
	]);
});

const students = (text: string) => readStudents(text, 'file.csv');

test.each([
	['no name column', students, 'student\nAvery\n', 'needs a column called name.'],
	['empty file', students, '', 'The file is empty.'],
	['size in words', readHotels, 'hotel,room_size,room_count\nFirst hotel,two,10\n', 'room_size “two”'],
	['two missing columns', readHotels, 'hotel\nFirst hotel\n', 'needs a column called room_size, room_count.'],
	['short row', students, 'name,class\nAvery\n', 'Row 2 of the file has 1 columns, but row 1 has 2.'],
	['open quote', students, 'name\n"Avery\n', 'Row 2 of the file has a quote mark'],
	['quote in a name', students, 'name\nZoë "Zed"\n', 'Row 2 of the file has a quote mark']
])('error: %s', (_, read, text, want) => {
	expect(() => read(text)).toThrow(want);
});

test('error: not UTF-8', () => {
	expect(() => readText(new Uint8Array([0x5a, 0x6f, 0xeb]).buffer)).toThrow('not UTF-8');
});

test('the templates of the CLI read back', () => {
	const template = (kind: string) => execFileSync(bin, ['template', kind], { encoding: 'utf8' });
	expect(students(template('students'))).toEqual(['Avery Example', 'Blake Example']);
	expect(readHotels(template('hotels')).map((h) => [h.name, h.rooms.length])).toEqual([
		['First hotel', 2],
		['Second hotel', 2],
		['Third hotel', 1]
	]);
});
