// What the tutor's journeys share: finding things on the tutor page by what a
// learner sees.
import { expect, type Locator, type Page } from '@playwright/test'

/** Where a Sticker is drawn, as a fraction of the 3D view's width and height. */
export interface ViewPoint {
  readonly x: number
  readonly y: number
}

// Where the 3×3's front face's center Sticker is drawn. The camera is fixed
// (spec #3, story 11), so this only moves if the camera does; the "Selected"
// check in clickSticker then fails and says so.
const FRONT_CENTER: ViewPoint = { x: 0.375, y: 0.59 }

/**
 * Clicks the Sticker drawn at a point of the 3D view, which selects it, and
 * waits for the tutor to say it is selected, by the name it gives it, such as
 * "front face, center". The 3D view is on the page a moment before the Cube
 * is drawn in it, and a click in that moment selects nothing, so this clicks
 * again until the selection shows. Selecting the same Sticker twice changes
 * nothing.
 */
export async function clickSticker(page: Page, at: ViewPoint, name: string): Promise<void> {
  const view = page.getByRole('img', { name: 'The Cube' })
  await expect(async () => {
    const box = await view.boundingBox()
    if (box === null) throw new Error('the 3D view is not visible')
    await view.click({ position: { x: box.width * at.x, y: box.height * at.y } })
    await expect(page.getByText(`Selected: ${name}`)).toBeVisible({ timeout: 1000 })
  }).toPass({ timeout: 10_000 })
}

/** Clicks the 3×3's front face's center Sticker, which selects it: see clickSticker. */
export async function clickFrontCenter(page: Page): Promise<void> {
  await clickSticker(page, FRONT_CENTER, 'front face, center')
}

/** Each Move in the Move history. */
export const moveHistory = (page: Page): Locator =>
  page.getByRole('list', { name: 'Move history' }).getByRole('listitem')

// A Turn a Scramble can hold, in standard notation: an outer Layer's, or on
// the 4×4 the Wide Turns Rw, Uw and Fw too.
const SCRAMBLE_TURN = `(?:[RLUDFB]|[RUF]w)[2']?`

/** The Scramble, as Turns in standard notation: 25 of them, as the 3×3's Scrambles have. */
export const scramble = (page: Page, turns = 25): Locator =>
  page
    .getByRole('region', { name: 'Scramble' })
    .getByText(new RegExp(`^(?:${SCRAMBLE_TURN} ){${turns - 1}}${SCRAMBLE_TURN}$`))

/** The Share button in the tutor's header. It waits for the Scramble to finish. */
export const shareButton = (page: Page): Locator => page.getByRole('button', { name: 'Share', exact: true })

/** The dialog Share opens: the share link, and Copy link. */
export const shareDialog = (page: Page): Locator => page.getByRole('dialog', { name: 'Share this Cube' })

/** The Solution panel: the Solve button, the Stage list and Playback. */
export const solutionPanel = (page: Page): Locator => page.getByRole('region', { name: 'Solution' })

/** Each Stage in the loaded Solution's Stage list, by name: the buttons that jump to it. */
export const stages = (page: Page): Locator =>
  solutionPanel(page).getByRole('list', { name: 'Stages' }).getByRole('button')

/** Playback's progress through the loaded Solution, as the Solution panel shows it. */
export const progress = (page: Page): Locator => solutionPanel(page).getByText(/^\d+ of \d+ Moves played$/)
