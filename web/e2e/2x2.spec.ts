import { expect, test, type Page } from '@playwright/test'
import {
  clickSticker,
  moveHistory,
  progress,
  scramble,
  shareButton,
  shareDialog,
  solutionPanel,
  stages,
  type ViewPoint,
} from './tutor.ts'

// The 2×2: eight corner Pieces meeting at the center, with no edges or
// centers, solved by its own three-Stage Method (ADR 0005).
test.use({ reducedMotion: 'reduce' })

// Where the 2×2's front face's top-left Sticker is drawn, as a fraction of
// the 3D view's width and height.
const FRONT_TOP_LEFT: ViewPoint = { x: 0.28, y: 0.45 }

// A 2×2 Scramble has 11 Turns.
const TURNS = 11

// The three Stages of the 2×2's Method, in order.
const METHOD = ['White corners', 'Yellow face', 'Yellow corners']

// The indicator the tutor shows while the Puzzle is solved.
const solvedIndicator = (page: Page) => page.getByRole('status').getByText('Solved', { exact: true })

const puzzleSwitch = (page: Page) => page.getByLabel('Puzzle', { exact: true }).locator('option:checked')

/** Opens a 2×2 as a Snapshot shared through the server: solved, with the Moves given. */
async function openShared2x2(page: Page, moves = ''): Promise<void> {
  const response = await page.request.post('/api/snapshots', { data: { scramble: '', moves, type: '2x2' } })
  expect(response.ok()).toBe(true)
  const { id } = (await response.json()) as { id: string }
  await page.goto(`/s/${id}`)
  await expect(puzzleSwitch(page)).toHaveText(/2×2/)
}

test.describe('selecting and turning', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/app/2x2')
    await expect(scramble(page, TURNS)).toBeVisible()
  })

  test('the keyboard steps the selection Sticker by Sticker, starting on the front face’s top-left', async ({ page }) => {
    // With no selection, the first press lands on the front face's top-left
    // Sticker: the 2×2 has no center to start on.
    await page.keyboard.press('d')
    await expect(page.getByText('Selected: front face, top-left')).toBeVisible()

    await page.keyboard.press('d')
    await expect(page.getByText('Selected: front face, top-right')).toBeVisible()

    await page.keyboard.press('s')
    await expect(page.getByText('Selected: front face, bottom-right')).toBeVisible()

    // Across the edge the front and right faces share on screen.
    await page.keyboard.press('d')
    await expect(page.getByText('Selected: right face, bottom-left')).toBeVisible()
  })

  test('a click selects the Sticker under it, and an arrow turns one of the 2×2’s Layers through it', async ({ page }) => {
    await clickSticker(page, FRONT_TOP_LEFT, 'front face, top-left')

    // Each arrow turns an outer Layer through it: a 2×2 has no middle Layer.
    for (const [direction, move] of [
      ['up', "L'"],
      ['down', 'L'],
      ['left', 'U'],
      ['right', "U'"],
    ]) {
      await expect(page.getByRole('button', { name: `Turn ${direction}: ${move}` })).toBeVisible()
    }
    await page.keyboard.press('ArrowUp')
    await expect(moveHistory(page)).toHaveText(["L'"])
  })
})

test('U D′ on a solved 2×2 leaves it “Solved”', async ({ page }) => {
  await openShared2x2(page)
  await expect(solvedIndicator(page)).toBeVisible()

  await clickSticker(page, FRONT_TOP_LEFT, 'front face, top-left')
  await page.keyboard.press('ArrowLeft')
  await expect(moveHistory(page)).toHaveText(['U'])
  await expect(solvedIndicator(page)).toBeHidden()

  await page.keyboard.press('s')
  await expect(page.getByText('Selected: front face, bottom-left')).toBeVisible()
  await page.keyboard.press('ArrowLeft')

  // The top and bottom Layers turned the same way, which only turns the whole 2×2.
  await expect(moveHistory(page)).toHaveText(['U', "D'"])
  await expect(solvedIndicator(page)).toBeVisible()
  // The solver agrees.
  await solutionPanel(page).getByRole('button', { name: 'Solve' }).click()
  await expect(solutionPanel(page).getByText('The Cube is already solved.')).toBeVisible()
})

test('Solve on /app/2x2 lists the 2×2’s Stages, and Playback plays them to “Solved”', async ({ page }) => {
  await page.goto('/app/2x2')
  await expect(scramble(page, TURNS)).toBeVisible()
  const panel = solutionPanel(page)

  await panel.getByRole('button', { name: 'Solve' }).click()

  // A Stage the Scramble happens to leave done is skipped, but never the first.
  await expect(stages(page).first()).toHaveText(METHOD[0] ?? '')
  const names = await stages(page).allTextContents()
  expect(METHOD.filter((stage) => names.includes(stage))).toEqual(names)
  await expect(solvedIndicator(page)).toBeHidden()
  const total = Number((await progress(page).textContent())?.match(/of (\d+)/)?.[1])
  expect(total).toBeGreaterThan(1)
  test.setTimeout(total * 400 + 30_000)

  await panel.getByRole('switch', { name: 'Pause at the end of each Stage' }).click()
  await panel.getByRole('button', { name: '4×', exact: true }).click()
  await panel.getByRole('button', { name: 'Play' }).click()

  await expect(progress(page)).toHaveText(`${total} of ${total} Moves played`, { timeout: total * 400 + 5000 })
  await expect(solvedIndicator(page)).toBeVisible()
})

test.describe('with motion', () => {
  test.use({ reducedMotion: 'no-preference' })

  // Each switch scrambles the new Puzzle while the old one's 3D view is still
  // on the page, until the tutor replaces it with the new Puzzle's.
  test('the Puzzle switch turns the tutor into a 2×2 and back, without an error', async ({ page }) => {
    const errors: Error[] = []
    page.on('pageerror', (error) => errors.push(error))
    const puzzle = page.getByLabel('Puzzle', { exact: true })
    await page.goto('/app')
    await expect(scramble(page)).toBeVisible()
    await expect(page.getByText('Scrambling…')).toBeHidden({ timeout: 4000 })

    await puzzle.selectOption({ label: '2×2' })
    await expect(page).toHaveURL(/\/app\/2x2$/)
    await expect(scramble(page, TURNS)).toBeVisible()
    await expect(page.getByText('Scrambling…')).toBeHidden({ timeout: 4000 })
    await clickSticker(page, FRONT_TOP_LEFT, 'front face, top-left')

    await puzzle.selectOption({ label: '3×3' })
    await expect(page).toHaveURL(/\/app$/)
    await expect(scramble(page)).toBeVisible()
    await expect(page.getByText('No Sticker selected.')).toBeVisible()
    await expect(page.getByText('Scrambling…')).toBeHidden({ timeout: 4000 })
    expect(errors).toEqual([])
  })
})

test('a 2×2 share link opens the same 2×2 and Move history in a fresh browser', async ({ page, browser }) => {
  await page.goto('/app/2x2')
  const shared = (await scramble(page, TURNS).textContent()) ?? ''
  await page.keyboard.press('d')
  await page.keyboard.press('ArrowUp')
  await page.keyboard.press('Shift+ArrowLeft')
  await expect(moveHistory(page)).toHaveText(["L'", 'y'])

  await shareButton(page).click()
  const link = shareDialog(page).getByRole('textbox', { name: 'Share link' })
  await expect(link).toHaveValue(/^http:\/\/127\.0\.0\.1:\d+\/s\/[\w-]{10}$/)
  const url = await link.inputValue()
  await shareDialog(page).getByRole('button', { name: 'Close' }).click()

  // Someone else, with nothing saved in their browser.
  const context = await browser.newContext({ reducedMotion: 'reduce' })
  const recipient = await context.newPage()
  await recipient.goto(url)

  await expect(puzzleSwitch(recipient)).toHaveText(/2×2/)
  await expect(scramble(recipient, TURNS)).toHaveText(shared)
  await expect(moveHistory(recipient)).toHaveText(["L'", 'y'])

  // Their first Move makes it their own Session, at the 2×2's address.
  await recipient.keyboard.press('d')
  await recipient.keyboard.press('ArrowDown')
  await expect(moveHistory(recipient)).toHaveText(["L'", 'y', 'L'])
  await expect(recipient).toHaveURL(/\/app\/2x2$/)
  await context.close()
})
