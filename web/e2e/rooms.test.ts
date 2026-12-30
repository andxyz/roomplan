import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { bin, expect, test } from './app.ts';
import { downloadPlan, enterHotels, exampleHotels, exampleStudents, openPlan, paste, readRooms } from './steps.ts';

// The rooms that `roomplan solve testdata/example.toml` prints.
export function goldenRooms(): Record<string, string[][]> {
	const text = readFileSync('../internal/cli/testdata/solve.txt', 'utf8');
	const hotels = text.split('\n\n').slice(1, -1);
	return Object.fromEntries(
		hotels.map((hotel) => {
			const [name, ...rooms] = hotel.split('\n');
			return [name, rooms.map((room) => room.slice(16).split(', '))];
		})
	);
}

test('the example has the rooms of the CLI', async ({ page }) => {
	await page.goto('/');
	await openPlan(page, '../testdata/example.toml');
	await expect(page.getByText('Everyone gets new roommates at every hotel.')).toBeVisible();
	expect(await readRooms(page)).toEqual(goldenRooms());
	await expect(page.getByRole('region', { name: 'Second hotel' })).toContainText('9 rooms');
	await page.getByText('Plan file for the command line').click();
	await expect(page.getByLabel('2027-01-roomplan_k7m2xq.toml')).toHaveValue(
		readFileSync('../testdata/example-rooms.toml', 'utf8')
	);
	await page.getByRole('button', { name: 'Copy plan file' }).click();
	await expect(page.getByRole('button', { name: 'Copied' })).toBeVisible();
});

test('repeated pairs are in words', async ({ page }) => {
	await page.goto('/');
	await page.getByRole('textbox', { name: 'Name' }).fill('Four friends');
	await page.getByRole('link', { name: 'Next: Students' }).click();
	await paste(page.getByLabel('Add a name, or paste a list'), 'Avery\nBlake\nCasey\nDevon');
	await page.getByRole('link', { name: 'Next: Hotels' }).click();
	const rooms: [number, number][] = [[2, 2]];
	await enterHotels(page, { 'First hotel': rooms, 'Second hotel': rooms, 'Third hotel': rooms, 'Fourth hotel': rooms });
	await page.getByRole('link', { name: 'Put students in rooms' }).click();
	await expect(page.getByText('2 pairs share a room again. This was the best mix found.')).toBeVisible();
	await expect(page.getByRole('region', { name: 'Fourth hotel' }).getByText(/ share again$/)).toHaveCount(2);
	await expect(page.getByText(/ share again$/)).toHaveCount(2);
});

test('a missing server gives a message and a second try', async ({ page }) => {
	await page.goto('/');
	await page.route('**/api/rooms', (route) => route.abort());
	await openPlan(page, '../testdata/example.toml');
	await expect(page.getByRole('alert')).toContainText('The Roomplan server gives no answer.');
	await page.unroute('**/api/rooms');
	await page.getByRole('button', { name: 'Try again' }).click();
	await expect(page.getByRole('region')).toHaveCount(3);
});

test('a tap on a name shows the roommates', async ({ page }) => {
	await page.goto('/');
	await openPlan(page, '../testdata/example.toml');
	const kai = page.getByRole('button', { name: 'Kai' });
	await kai.first().click();
	await expect(page.locator('[aria-pressed=true]')).toHaveText(['Kai', 'Kai', 'Kai']);
	const panel = page.getByRole('region', { name: 'Roommates of Kai' });
	await expect(panel).toBeInViewport();
	await expect(panel.getByRole('definition')).toHaveText(['Winter', 'Indigo', 'Avery, Taylor']);
	await kai.first().click();
	await expect(panel).toBeHidden();

	await page.getByRole('button', { name: 'Quinn' }).first().click();
	await expect(page.getByRole('definition').first()).toHaveText('Room to themselves');
	await page.getByRole('button', { name: 'Close' }).click();
	await expect(page.getByRole('definition')).toHaveCount(0);
});

test('a trip from scratch: reshuffle, save, reload, and open the file in a new tab', async ({ page, context }) => {
	await page.goto('/');
	await page.getByRole('textbox', { name: 'Name' }).fill('Winter trip');
	await page.getByRole('link', { name: 'Next: Students' }).click();
	await paste(page.getByLabel('Add a name, or paste a list'), exampleStudents.join('\n'));
	await page.getByRole('link', { name: 'Next: Hotels' }).click();
	await enterHotels(page, exampleHotels);
	await page.getByRole('link', { name: 'Put students in rooms' }).click();
	const first = await readRooms(page);
	await page.getByRole('button', { name: 'Reshuffle' }).click();
	await expect.poll(() => readRooms(page)).not.toEqual(first);
	const rooms = await readRooms(page);

	const save = page.getByRole('button', { name: 'Save these rooms' });
	await save.click();
	await expect(page.getByText('Rooms saved.')).toContainText('Download the plan file to keep this trip.');
	await expect(save).toBeHidden();
	await page.reload();
	expect(await readRooms(page)).toEqual(rooms);
	await expect(page.getByText('Rooms saved.')).toBeVisible();
	await expect(save).toBeHidden();

	const { path } = await downloadPlan(page);
	await expect(page.getByText('Rooms saved.')).not.toContainText('Download');
	const tab = await context.newPage();
	await tab.goto('/');
	await openPlan(tab, path);
	expect(await readRooms(tab)).toEqual(rooms);
	await expect(tab.getByText('Rooms saved.')).toBeVisible();
	await tab.getByRole('button', { name: 'Reshuffle' }).click();
	await expect(tab.getByRole('button', { name: 'Save these rooms' })).toBeVisible();
});

test('a save after a new name keeps one trip in the history store', async ({ page, db }) => {
	const saved = () => execFileSync(bin, ['history', 'list', '--db', db], { encoding: 'utf8' });
	await page.goto('/');
	await openPlan(page, '../testdata/example.toml');
	await page.getByRole('button', { name: 'Save these rooms' }).click();
	await expect(page.getByText('Rooms saved.')).toBeVisible();
	expect(saved()).toContain('Winter trip');

	await page.getByRole('link', { name: 'Trip' }).click();
	await page.getByRole('textbox', { name: 'Name' }).fill('Ski trip');
	await page.getByRole('navigation').getByRole('link', { name: 'Rooms' }).click();
	await page.getByRole('button', { name: 'Save these rooms' }).click();
	await expect(page.getByText('Rooms saved.')).toBeVisible();
	expect(saved()).toContain('Ski trip');
	expect(saved()).not.toContain('Winter trip');
});

test('a stay that is over keeps its rooms', async ({ page, context }) => {
	await page.goto('/');
	await openPlan(page, '../testdata/example.toml');
	await expect(page.getByRole('button', { name: 'Save these rooms' })).toBeVisible();
	await expect(page.getByRole('checkbox')).toHaveCount(0);
	await page.getByRole('button', { name: 'Save these rooms' }).click();
	const before = await readRooms(page);
	const stays = page.getByRole('checkbox', { name: 'We’ve stayed here, keep these rooms' });
	await stays.nth(1).check();
	await expect(stays.nth(0)).toBeChecked();
	await stays.nth(1).uncheck();
	await expect(stays.nth(0)).toBeChecked();
	await expect(stays.nth(2)).not.toBeChecked();
	expect(await readRooms(page)).toEqual(before);

	await page.getByRole('link', { name: 'Students' }).click();
	await page.getByRole('button', { name: 'Remove Kai' }).click();
	await page.getByRole('link', { name: 'Next: Hotels' }).click();
	const card = page.getByRole('article').first();
	await expect(card).toContainText('You’ve stayed here');
	await expect(card.getByRole('textbox')).toHaveCount(0);
	await expect(page.getByRole('button', { name: 'Move Second hotel earlier' })).toBeDisabled();
	await page.getByRole('link', { name: 'Put students in rooms' }).click();

	const check = async (on: typeof page) => {
		const rooms = await readRooms(on);
		expect(rooms['First hotel']).toEqual(before['First hotel']);
		for (const later of ['Second hotel', 'Third hotel']) {
			expect(rooms[later].flat()).toHaveLength(20);
			expect(rooms[later].flat()).not.toContain('Kai');
		}
		return rooms;
	};
	const changed = await check(page);
	await page.getByRole('button', { name: 'Kai' }).click();
	await expect(page.getByRole('definition')).toHaveText(['Winter', 'Not at this hotel', 'Not at this hotel']);
	await page.getByRole('button', { name: 'Reshuffle later hotels' }).click();
	await expect.poll(() => readRooms(page)).not.toEqual(changed);
	const rooms = await check(page);

	const { path } = await downloadPlan(page);
	const tab = await context.newPage();
	await tab.goto('/');
	await openPlan(tab, path);
	expect(await check(tab)).toEqual(rooms);
	await expect(tab.getByRole('checkbox').first()).toBeChecked();
	await tab.getByRole('checkbox').last().check();
	await expect(tab.getByRole('button', { name: 'Reshuffle later hotels' })).toBeHidden();
});

test('a stay can open again on the Hotels step', async ({ page }) => {
	await page.goto('/');
	await openPlan(page, '../testdata/example-stayed.toml');
	await page.getByRole('link', { name: 'Hotels' }).click();
	await page.getByRole('button', { name: 'Change this hotel' }).click();
	await expect(page.getByLabel('Name of hotel 1')).toHaveValue('First hotel');
	await page.getByRole('button', { name: 'Undo' }).click();
	await expect(page.getByText('You’ve stayed here')).toBeVisible();
});

test('the next trip of the class avoids the saved pairs', async ({ page }) => {
	await page.goto('/');
	await openPlan(page, '../testdata/example.toml');
	await page.getByRole('button', { name: 'Save these rooms' }).click();
	await expect(page.getByText('Rooms saved.')).toBeVisible();
	const first = pairs(await readRooms(page));
	await downloadPlan(page);

	await page.getByRole('button', { name: 'More' }).click();
	await page.getByRole('button', { name: 'New trip with these students' }).click();
	await expect(page.getByRole('textbox', { name: 'Name' })).toHaveValue('');
	await page.getByRole('textbox', { name: 'Name' }).fill('Spring trip');
	await page.getByRole('link', { name: 'Next: Students' }).click();
	await expect(page.getByRole('listitem')).toHaveCount(21);
	await page.getByRole('link', { name: 'Next: Hotels' }).click();
	await expect(page.getByRole('article')).toHaveCount(0);
	await enterHotels(page, exampleHotels);
	await page.getByRole('link', { name: 'Put students in rooms' }).click();
	const second = pairs(await readRooms(page));
	expect(second.length).toBe(first.length);
	expect(second.filter((pair) => first.includes(pair))).toEqual([]);
	await expect(page.getByText('Everyone gets new roommates at every hotel.')).toBeVisible();

	page.once('dialog', (dialog) => dialog.accept());
	await page.getByRole('button', { name: 'More' }).click();
	await page.getByRole('button', { name: 'New trip', exact: true }).click();
	await expect(page.getByRole('link', { name: 'Students' }).first()).toContainText('0');
	await page.getByRole('button', { name: 'More' }).click();
	await expect(page.getByRole('button', { name: 'New trip with these students' })).toBeHidden();
});

function pairs(hotels: Record<string, string[][]>): string[] {
	const rooms = Object.values(hotels).flat();
	return rooms.flatMap((room) => room.flatMap((a) => room.filter((b) => a < b).map((b) => `${a} and ${b}`)));
}
