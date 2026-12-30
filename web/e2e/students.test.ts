import { expect, test } from './app.ts';
import { exampleStudents, paste } from './steps.ts';

test('a pasted class with a repeated name', async ({ page }) => {
	await page.goto('/students');
	const input = page.getByLabel('Add a name, or paste a list');
	await expect(page.getByRole('button', { name: 'Remove all' })).toBeHidden();

	await paste(input, exampleStudents.join('\n'));
	await expect(page.getByText('Added 21 names.')).toBeVisible();
	await expect(page.getByRole('listitem')).toHaveCount(21);

	await input.fill('kai');
	await input.press('Enter');
	await expect(input).toHaveValue('');
	await expect(input).toBeFocused();
	const repeats = page.getByRole('listitem').filter({ hasText: 'repeat' });
	await expect(repeats).toHaveCount(2);
	await expect(repeats.first().getByRole('textbox')).toHaveValue('Kai');
	await expect(repeats.last().getByRole('textbox')).toHaveValue('kai');

	await page.getByLabel('Student 22').fill('Kai B');
	await expect(repeats).toHaveCount(0);
	await page.getByRole('button', { name: 'Remove Avery' }).click();
	await expect(page.getByLabel('Student 1', { exact: true })).toHaveValue('Blake');

	await page.getByRole('button', { name: 'Remove all' }).click();
	await expect(page.getByRole('listitem')).toHaveCount(0);
	await page.getByRole('button', { name: 'Undo' }).click();
	await expect(page.getByRole('listitem')).toHaveCount(21);
});
