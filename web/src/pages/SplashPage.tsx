import { MotionConfig, motion } from 'motion/react'
import { PUZZLE_IDS, puzzleOf } from '../puzzles/registry.ts'
import { viewOf } from '../puzzles/views.ts'
import { Link } from '../routing/Link.tsx'
import { pathOf } from '../routing/route.ts'
import { PuzzlePicture } from '../scene/PuzzlePicture.tsx'
import { PuzzleView } from '../scene/PuzzleView.tsx'
import { usePrefersReducedMotion } from '../scene/usePrefersReducedMotion.ts'
import { SPLASH_PUZZLE, SPLASH_STILL } from '../splash/recording.ts'
import { useSplashLoop } from '../splash/useSplashLoop.ts'

const rise = (from: number, delay = 0) => ({
  initial: { opacity: 0, y: from },
  animate: { opacity: 1, y: 0 },
  transition: { duration: 0.7, delay, ease: 'easeOut' },
} as const)

// How the splash page draws its Puzzle, in 3D and in the still picture.
const { look } = viewOf(SPLASH_PUZZLE)

// The Puzzles the splash picker offers, each a way into the tutor at that
// Puzzle's address: every registered Puzzle, in the registry's order.
const PICKS: readonly { to: string; label: string }[] = PUZZLE_IDS.map((id) => ({
  to: pathOf(id),
  label: `Solve the ${puzzleOf(id).name}`,
}))

// The splash page: the name, the Cube solving itself over a slowly moving
// gradient, and the way into the tutor. It makes no server calls; the Cube
// starts scrambled and plays a recorded Solution, then fades back to the
// scrambled Cube and plays it again. Under reduced motion the Cube is a still
// image and the gradient stops.
export function SplashPage() {
  const reduceMotion = usePrefersReducedMotion()

  return (
    // Under reduced motion, transitions fade instead of moving.
    <MotionConfig reducedMotion="user">
      <motion.main
        className="splash"
        initial={{ opacity: 0 }}
        animate={{ opacity: 1 }}
        exit={{ opacity: 0 }}
        transition={{ duration: 0.3 }}
      >
        {reduceMotion ? <StillCube /> : <LoopingCube />}
        <motion.header className="splash-title" {...rise(-24)}>
          <h1>Cubular</h1>
          <p>Learn to solve the Cube one Stage at a time.</p>
        </motion.header>
        {/* A Puzzle picker: each CTA starts the tutor on its Puzzle. */}
        <motion.div className="splash-start" {...rise(24, 0.35)} role="group" aria-label="Pick a Puzzle to solve">
          {PICKS.map(({ to, label }) => (
            <motion.span
              key={to}
              whileHover={{ scale: 1.05, transition: { duration: 0.15 } }}
              whileTap={{ scale: 0.97, transition: { duration: 0.1 } }}
            >
              <Link className="button" to={to}>
                {label}
              </Link>
            </motion.span>
          ))}
        </motion.div>
      </motion.main>
    </MotionConfig>
  )
}

// Only the Cube fades between passes, not the page around it, taking 0.3 s
// to fade out and 0.3 s to fade back in. It tells the loop once each fade has
// finished, so the loop changes the Cube only while it's invisible. It starts
// shown: the first pass fades in with the page.
function LoopingCube() {
  const { queue, faded, fadeFinished } = useSplashLoop()
  return (
    <motion.div
      className="splash-cube-fade"
      initial={false}
      animate={{ opacity: faded ? 0 : 1 }}
      transition={{ duration: 0.3, ease: 'easeInOut' }}
      onAnimationComplete={fadeFinished}
    >
      <PuzzleView look={look} queue={queue} label="The Cube solving itself" className="splash-cube" />
    </motion.div>
  )
}

// A picture rather than a 3D view, so it needs no WebGL.
function StillCube() {
  return (
    <PuzzlePicture
      look={look}
      state={SPLASH_STILL}
      label="The Cube partway through being solved, with its white layer finished"
      className="splash-cube"
    />
  )
}
