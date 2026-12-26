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

// /app/3x3 opens the 3×3 too, and the address bar settles on /app, the 3×3's
// own address, which /app has always been.
test('a hard load of /app/3x3 opens the 3×3 tutor at /app', async ({ page }) => {
  const response = await page.goto('/app/3x3')

  expect(response?.status()).toBe(200)
  await expect(page.getByRole('heading', { name: 'Tutor' })).toBeVisible()
  await expect(page.getByLabel('Puzzle', { exact: true }).locator('option:checked')).toHaveText(/3×3/)
  await expect(page).toHaveURL('/app')
})

// A saved 2×2 Session isn't what /app/3x3 asks for, so it starts a fresh 3×3.
test('/app/3x3 starts a 3×3 over a saved 2×2 Session', async ({ page }) => {
  await page.goto('/app/2x2')
  await expect(page.getByLabel('Puzzle', { exact: true }).locator('option:checked')).toHaveText(/2×2/)

  await page.goto('/app/3x3')

  await expect(page.getByLabel('Puzzle', { exact: true }).locator('option:checked')).toHaveText(/3×3/)
})
