import { expect, type FileChooser, type Locator, type Page } from '@playwright/test';

export const exampleStudents =
	'Avery Blake Casey Devon Emery Finley Gray Harper Indigo Jordan Kai Logan Morgan Noel Oakley Parker Quinn Riley Sage Taylor Winter'.split(
		' '
	);

// The clipboard of a browser needs a permission, so this sends the event that a paste gives.
export async function paste(input: Locator, text: string) {
	await input.evaluate((element, text) => {
		const clipboardData = new DataTransfer();
		clipboardData.setData('text/plain', text);
		element.dispatchEvent(new ClipboardEvent('paste', { clipboardData, bubbles: true, cancelable: true }));
	}, text);
}

export const exampleHotels: Record<string, [count: number, size: number][]> = {
	'First hotel': [
		[10, 2],
		[1, 1]
	],
	'Second hotel': [
		[6, 2],
		[3, 3]
	],
	'Third hotel': [[7, 3]]
};

export async function enterHotels(page: Page, hotels = exampleHotels) {
	for (const [name, rooms] of Object.entries(hotels)) {
		await page.getByRole('button', { name: 'Add a hotel' }).click();
		const card = page.getByRole('article').last();
		await expect(card.getByPlaceholder('Hotel name')).toBeFocused();
		await page.keyboard.type(name);
		for (const [i, [count, size]] of rooms.entries()) {
			if (i > 0) await card.getByRole('button', { name: 'Add a room size' }).click();
			const group = card.getByRole('group').nth(i);
			await group.getByLabel('Number of rooms').fill(String(count));
			await group.getByLabel('Number of beds in each room').fill(String(size));
		}
	}
}

export async function downloadPlan(page: Page, button = 'Download plan file') {
	const waiting = page.waitForEvent('download');
	await page.getByRole('button', { name: button }).click();
	const download = await waiting;
	return { path: await download.path(), name: download.suggestedFilename() };
}

type Files = Parameters<FileChooser['setFiles']>[0];

export async function openPlan(page: Page, file: Files) {
	await page.getByRole('button', { name: 'More' }).click();
	const waiting = page.waitForEvent('filechooser');
	await page.getByRole('button', { name: 'Open plan file' }).click();
	await (await waiting).setFiles(file);
}

export async function readRooms(page: Page): Promise<Record<string, string[][]>> {
	await expect(page.getByRole('region').first()).toBeVisible();
	return page.evaluate(() => {
		const hotels: Record<string, string[][]> = {};
		for (const hotel of document.querySelectorAll('[data-hotel]')) {
			hotels[hotel.getAttribute('aria-label') ?? ''] = [...hotel.querySelectorAll('ol > li')].map((room) =>
				[...room.querySelectorAll('[data-student]')].map((bed) => bed.textContent.trim())
			);
		}
		return hotels;
	});
}
