import { expect, test } from './app.ts';
import { enterHotels, exampleStudents, paste } from './steps.ts';

test('the Rooms step lists the problems, and Fix opens the step', async ({ page }) => {
	await page.goto('/rooms');
	const rooms = page.getByRole('navigation').getByRole('link', { name: 'Rooms' });
	await expect(rooms).toContainText('3 to fix');
	await expect(page.getByRole('listitem')).toHaveCount(3);

	await page.getByRole('link', { name: 'Fix: Give the trip a name.' }).click();
	await page.getByRole('textbox', { name: 'Name' }).fill('Winter trip');
	await rooms.click();
	await page.getByRole('link', { name: 'Fix: Add at least one student.' }).click();
	await expect(page.getByRole('list')).toHaveCount(0);
	await paste(page.getByLabel('Add a name, or paste a list'), [...exampleStudents, 'kai'].join('\n'));
	await expect(page.getByText(/^Kai is in the list twice\./)).toBeVisible();
	await page.getByRole('button', { name: 'Remove kai' }).last().click();

	await rooms.click();
	await expect(page.getByText('Fix this first, then Roomplan can fill the rooms.')).toBeVisible();
	await page.getByRole('link', { name: 'Fix: Add at least one hotel.' }).click();
	await enterHotels(page);
	await expect(rooms).toContainText('Ready');
	await rooms.click();
	await expect(page.getByRole('heading', { level: 1 })).toHaveText('Winter trip');
});

test('two hotels can have the same problem', async ({ page }) => {
	await page.goto('/students');
	await paste(page.getByLabel('Add a name, or paste a list'), exampleStudents.join('\n'));
	await page.getByRole('link', { name: 'Next: Hotels' }).click();
	await enterHotels(page, { 'First hotel': [[10, 2]] });
	await enterHotels(page, { 'First hotel': [[10, 2]] });
	await expect(page.getByText('First hotel needs 1 more bed.')).toHaveCount(2);
	await page.getByRole('link', { name: 'Put students in rooms' }).click();
	await expect(page.getByRole('listitem')).toHaveCount(4);
});
