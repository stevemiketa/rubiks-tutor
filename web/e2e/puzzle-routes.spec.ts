import { expect, test } from '@playwright/test'

// Each Puzzle's tutor is at /app/<id>, and the server serves the app there
// as it does at /app, so a link to one, or a reload, opens it (ADR 0005).
test.use({ reducedMotion: 'reduce' })

test('a hard load of /app/2x2 opens the 2×2 tutor', async ({ page }) => {
  const response = await page.goto('/app/2x2')

  expect(response?.status()).toBe(200)
  await expect(page.getByRole('heading', { name: 'Tutor' })).toBeVisible()
  await expect(page.getByLabel('Puzzle', { exact: true }).locator('option:checked')).toHaveText(/2×2/)

  await page.reload()

  await expect(page).toHaveURL('/app/2x2')
  await expect(page.getByLabel('Puzzle', { exact: true }).locator('option:checked')).toHaveText(/2×2/)
})
