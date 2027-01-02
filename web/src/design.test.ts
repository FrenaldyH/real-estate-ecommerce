// DESIGN.md is the source of the colours; this fails when index.css drifts away from it.
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { test } from 'node:test'

const read = (path: string) => readFileSync(new URL(path, import.meta.url), 'utf8')
const between = (text: string, start: string, end: string) => text.split(start)[1]!.split(end)[0]!
const colours = (text: string, pattern: RegExp) => Object.fromEntries([...text.matchAll(pattern)].map((m) => [m[1]!, m[2]!.toLowerCase()]))

const design = between(read('../DESIGN.md'), '\ncolors:\n', '\ntypography:')
const css = read('./index.css')

for (const [mode, inDesign, inCss] of [
  ['light', between(design, '  light:\n', '  dark:'), between(css, '@theme static {', '\n}')],
  ['dark', design.split('  dark:\n')[1]!, between(css, "[data-theme='gelap'] {", '\n  }')],
] as const) {
  test(`${mode} colours match DESIGN.md`, () => {
    const actual = colours(inCss, /--color-([\w-]+): (#\w+);/g)
    delete actual.accent // the same in both modes, so it is not part of a group
    assert.deepEqual(actual, colours(inDesign, /^ {4}([\w-]+): "(#\w+)"/gm))
  })
}
