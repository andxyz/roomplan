import { expect, test } from './app.ts';

const file = (name: string, content: string | Buffer) => ({
	name,
	mimeType: 'text/csv',
	buffer: Buffer.from(content as string)
});

test('students and hotels come from files, and undo removes them', async ({ page }) => {
	await page.goto('/students');
	await page.getByLabel('Student file').setInputFiles(file('class.csv', '\ufeffName,Class\r\nAvery,7B\r\nZoë,7B\r\n'));
	await expect(page.getByText('Added 2 names from class.csv.')).toBeVisible();
	await expect(page.getByLabel('Student 2')).toHaveValue('Zoë');
	await page.getByRole('button', { name: 'Undo' }).click();
	await expect(page.getByRole('listitem')).toHaveCount(0);

	await page.getByRole('link', { name: 'Next: Hotels' }).click();
	const input = page.getByLabel('Hotel file');
	await input.setInputFiles(file('hotels.csv', 'hotel,room_size,room_count\nFirst hotel,2,ten\n'));
	await expect(page.getByText('First hotel: room_size “2” and room_count “ten” must be whole numbers.')).toBeVisible();
	await input.setInputFiles(file('hotels.csv', 'hotel,room_size,room_count\nFirst hotel,2,10\nFirst hotel,1,1\n'));
	await expect(page.getByText('Added 1 hotel from hotels.csv.')).toBeVisible();
	await expect(page.getByText('21 beds', { exact: true })).toBeVisible();
});

test('a file that is not UTF-8 changes nothing', async ({ page }) => {
	await page.goto('/students');
	await page.getByLabel('Student file').setInputFiles(file('old.csv', Buffer.from('name\nZo\xeb\n', 'latin1')));
	await expect(page.getByText('This file is not UTF-8 text. In Excel, save it as CSV UTF-8.')).toBeVisible();
	await expect(page.getByRole('listitem')).toHaveCount(0);
});
