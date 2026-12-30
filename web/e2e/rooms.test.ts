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
