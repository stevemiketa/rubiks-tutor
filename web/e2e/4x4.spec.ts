import { expect, test, type Page } from '@playwright/test'
import {
  moveHistory,
  progress,
  scramble,
  shareButton,
  shareDialog,
  solutionPanel,
  stages,
} from './tutor.ts'

// The 4×4: four slabs each way, with Inner slabs between its faces and no
// fixed centers, solved by Reduction (ADR 0006, ADR 0007).
test.use({ reducedMotion: 'reduce' })

// A 4×4 Scramble has 40 Turns.
const TURNS = 40

// The Turn controls' button for an arrow, by the Move it makes, such as "Turn up: Rw".
const turnButton = (page: Page, direction: string, move: string) =>
  page.getByRole('button', { name: `Turn ${direction}: ${move}`, exact: true })

const puzzleSwitch = (page: Page) => page.getByLabel('Puzzle', { exact: true }).locator('option:checked')

// The indicator the tutor shows while the Puzzle is solved.
const solvedIndicator = (page: Page) => page.getByRole('status').getByText('Solved', { exact: true })

// The fourteen Stages of Reduction, in order.
const METHOD = [
  'White center block',
  'Yellow center block',
  'Side center blocks',
  'Edge pairs',
  'Last two edge pairs',
  'White cross',
  'White corners',
  'Middle layer',
  'Edge-flip parity',
  'Yellow cross',
  'Yellow face',
  'Yellow corners',
  'Edge-swap parity',
  'Yellow edges',
]

// A 4×4 Scramble that needs both Parities: the pinned case in
// internal/server/testdata/solutions.json. It follows the 4×4's Scramble
// rules, so the tutor could make it.
const BOTH_PARITIES =
  "Fw' F' D' R L' D' B R' B U2 F B' Uw2 Rw' R2 Uw2 U2 L2 R Uw2 F L Rw' Uw L' R Uw F2 U R' L2 F' Uw2 F' Rw2 Uw2 B L' F' R'"

/**
 * Opens /app/4x4 on a pinned Scramble, with no Moves made. A journey can't
 * choose the Scramble /app/4x4 plays, so it shares it as a Snapshot through
 * the server and opens its link, which leaves that Session saved in the
 * browser, and then /app/4x4 picks it up.
 */
async function open4x4(page: Page, pinned: string): Promise<void> {
  const response = await page.request.post('/api/snapshots', { data: { scramble: pinned, moves: '', type: '4x4' } })
  expect(response.ok()).toBe(true)
  const { id } = (await response.json()) as { id: string }
  await page.goto(`/s/${id}`)
  await expect(scramble(page, TURNS)).toHaveText(pinned)

  await page.goto('/app/4x4')
  await expect(puzzleSwitch(page)).toHaveText(/4×4/)
  await expect(scramble(page, TURNS)).toHaveText(pinned)
  await expect(moveHistory(page)).toHaveCount(0)
}

test.describe('selecting and turning', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/app/4x4')
    await expect(scramble(page, TURNS)).toBeVisible()
  })

  test('an arrow on an inner column turns its Inner slab, Alt grows the selection into Wide Turns, and Esc shrinks it', async ({
    page,
  }) => {
    // The first press lands on the top-left Sticker of the front face's
    // Center block, and the next on the inner column beside the right face.
    await page.keyboard.press('w')
    await expect(page.getByText('Selected: front face, row 2, column 2')).toBeVisible()
    await page.keyboard.press('d')
    await expect(page.getByText('Selected: front face, row 2, column 3')).toBeVisible()
    await expect(turnButton(page, 'up', '2R')).toBeVisible()
    await expect(turnButton(page, 'down', "2R'")).toBeVisible()
    await page.keyboard.press('ArrowUp')
    await expect(moveHistory(page)).toHaveText(['2R'])

    // Alt + D takes in the right face's column too, so the same arrow turns
    // both slabs, as one Move.
    await page.keyboard.press('Alt+KeyD')
    const twoColumns = page.getByText(
      'Selected: 2 Stickers, front face, row 2, column 3 to front face, row 2, column 4',
    )
    await expect(twoColumns).toBeVisible()
    await expect(turnButton(page, 'up', 'Rw')).toBeVisible()
    await page.keyboard.press('ArrowUp')
    await expect(moveHistory(page)).toHaveText(['2R', 'Rw'])

    // The selection already reaches the right face, so another Alt + D
    // changes nothing. Alt + A grows it the other way, to three slabs.
    await page.keyboard.press('Alt+KeyD')
    await expect(twoColumns).toBeVisible()
    await page.keyboard.press('Alt+KeyA')
    const threeColumns = page.getByText(
      'Selected: 3 Stickers, front face, row 2, column 2 to front face, row 2, column 4',
    )
    await expect(threeColumns).toBeVisible()
    await expect(turnButton(page, 'up', '3Rw')).toBeVisible()
    await expect(turnButton(page, 'down', "3Rw'")).toBeVisible()
    await page.keyboard.press('ArrowUp')
    await expect(moveHistory(page)).toHaveText(['2R', 'Rw', '3Rw'])

    // Three columns is as wide as a Wide Turn goes.
    await page.keyboard.press('Alt+KeyA')
    await expect(threeColumns).toBeVisible()
    await expect(turnButton(page, 'up', '3Rw')).toBeVisible()

    // Esc shrinks the selection back to the Sticker selected first, and then clears it.
    await page.keyboard.press('Escape')
    await expect(page.getByText('Selected: front face, row 2, column 3')).toBeVisible()
    await expect(turnButton(page, 'up', '2R')).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(page.getByText('No Sticker selected.')).toBeVisible()
    await expect(moveHistory(page)).toHaveText(['2R', 'Rw', '3Rw'])
  })
})

test('Solve on /app/4x4 lists Reduction’s Stages, both Parities among them, and Playback plays them to “Solved”', async ({
  page,
}) => {
  await open4x4(page, BOTH_PARITIES)
  const panel = solutionPanel(page)

  await panel.getByRole('button', { name: 'Solve' }).click()

  await expect(stages(page)).toHaveText(METHOD)
  for (const parity of ['Edge-flip parity', 'Edge-swap parity']) {
    await expect(panel.getByRole('list', { name: `${parity} Moves` }).getByRole('listitem')).not.toHaveCount(0)
  }
  await expect(solvedIndicator(page)).toBeHidden()
  const total = Number((await progress(page).textContent())?.match(/of (\d+)/)?.[1])
  expect(total).toBeGreaterThan(1)
  // A 4×4's Solution runs to about 300 Moves, which Playback at 4× plays in
  // about 20 seconds: a quarter Turn takes about 60 ms, and a half Turn 90.
  test.setTimeout(total * 200 + 30_000)

  await panel.getByRole('switch', { name: 'Pause at the end of each Stage' }).click()
  await panel.getByRole('button', { name: '4×', exact: true }).click()
  await panel.getByRole('button', { name: 'Play' }).click()

  await expect(progress(page)).toHaveText(`${total} of ${total} Moves played`, { timeout: total * 200 + 5000 })
  await expect(solvedIndicator(page)).toBeVisible()
})

test('a 4×4 share link opens the same 4×4 and Move history in a fresh browser', async ({ page, browser }) => {
  await page.goto('/app/4x4')
  const shared = (await scramble(page, TURNS).textContent()) ?? ''
  // An Inner slab, both Inner slabs (M), and a Puzzle rotation.
  await page.keyboard.press('w')
  await page.keyboard.press('ArrowUp')
  await page.keyboard.press('Alt+KeyD')
  await page.keyboard.press('ArrowDown')
  await page.keyboard.press('Shift+ArrowLeft')
  await expect(moveHistory(page)).toHaveText(["2L'", 'M', 'y'])

  await shareButton(page).click()
  const link = shareDialog(page).getByRole('textbox', { name: 'Share link' })
  await expect(link).toHaveValue(/^http:\/\/127\.0\.0\.1:\d+\/s\/[\w-]{10}$/)
  const url = await link.inputValue()
  await shareDialog(page).getByRole('button', { name: 'Close' }).click()

  // Someone else, with nothing saved in their browser.
  const context = await browser.newContext({ reducedMotion: 'reduce' })
  const recipient = await context.newPage()
  await recipient.goto(url)

  await expect(puzzleSwitch(recipient)).toHaveText(/4×4/)
  await expect(scramble(recipient, TURNS)).toHaveText(shared)
  await expect(moveHistory(recipient)).toHaveText(["2L'", 'M', 'y'])

  // Their first Move makes it their own Session, at the 4×4's address.
  await recipient.keyboard.press('w')
  await recipient.keyboard.press('ArrowDown')
  await expect(moveHistory(recipient)).toHaveText(["2L'", 'M', 'y', '2L'])
  await expect(recipient).toHaveURL(/\/app\/4x4$/)
  await context.close()
})
