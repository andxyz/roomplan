import { expect, test } from './app.ts';
import { enterHotels, exampleStudents, paste } from './steps.ts';

test('the hotels of the example have a bed for each student', async ({ page }) => {
	await page.goto('/students');
	await paste(page.getByLabel('Add a name, or paste a list'), exampleStudents.join('\n'));
	await page.getByRole('link', { name: 'Next: Hotels' }).click();
	await enterHotels(page);
	await expect(page.getByText('21 beds for 21 students, none spare')).toHaveCount(3);

	const third = page.getByRole('article', { name: 'Hotel 3' });
	await third.getByRole('button', { name: 'Fewer rooms' }).click();
	await expect(third.getByText('18 beds for 21 students, 3 more needed')).toBeVisible();
	await third.getByRole('button', { name: 'More beds in each room' }).click();
	await expect(third.getByText('24 beds for 21 students, 3 spare')).toBeVisible();
	await third.getByLabel('Number of rooms').fill('0');
	await expect(third.getByLabel('Number of rooms')).toHaveValue('');
	await third.getByLabel('Number of rooms').fill('7 rooms');
	await expect(third.getByLabel('Number of rooms')).toHaveValue('7');
});

test('a hotel moves with the keyboard, and undo brings it back', async ({ page }) => {
	await page.goto('/hotels');
	await enterHotels(page);
	const names = page.getByPlaceholder('Hotel name');
	const up = page.getByRole('button', { name: 'Move Third hotel earlier' });
	await up.press('Enter');
	await expect(up).toBeFocused();
	await up.press('Enter');
	await expect(names.first()).toHaveValue('Third hotel');
	await expect(names.first()).toBeFocused();
	await page.getByRole('button', { name: 'Remove First hotel' }).click();
	await expect(names).toHaveCount(2);
	await expect(page.getByText('Removed First hotel.')).toBeVisible();
	await page.getByRole('button', { name: 'Undo' }).click();
	await expect(names.nth(1)).toHaveValue('First hotel');
});
