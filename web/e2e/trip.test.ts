import { expect, test } from './app.ts';

test('a reload keeps the trip', async ({ page }) => {
	await page.goto('/');
	await page.getByLabel('Name').fill('Winter trip');
	await page.getByLabel('Month').selectOption('January');
	await page.getByLabel('Year').fill('2027');
	await page.reload();
	await expect(page.getByLabel('Name')).toHaveValue('Winter trip');
	await expect(page.getByRole('link', { name: 'Trip' })).toContainText('Jan 2027');
});

test('the step bar and the back button move between the steps', async ({ page }) => {
	await page.goto('/');
	await page.getByRole('link', { name: 'Next: Students' }).click();
	await expect(page.getByRole('heading', { level: 1 })).toHaveText('Students');
	const steps = page.getByRole('navigation', { name: 'Trip steps' });
	for (const step of ['Hotels', 'Rooms', 'Trip']) {
		await steps.getByRole('link', { name: step }).click();
		await expect(page.getByRole('heading', { level: 1 })).toHaveText(step);
		await expect(steps.locator('[aria-current=step]')).toContainText(step);
	}
	await page.goBack();
	await expect(page.getByRole('heading', { level: 1 })).toHaveText('Rooms');
});

test('the page sends no request to another host', async ({ page, baseURL }) => {
	const hosts = new Set<string>();
	page.on('request', (request) => hosts.add(new URL(request.url()).origin));
	await page.goto('/');
	await expect(page.getByText(/^roomplan v?\S+/)).toBeVisible();
	await page.evaluate(() => document.fonts.ready);
	expect([...hosts]).toEqual([baseURL]);
});
