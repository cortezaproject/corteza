import { describe, it, expect } from 'vitest'
import { check, classToken, offences, pattern, tag, type Rule } from './ratchet'

const rule: Rule = { id: 'tag', what: 'Tag', use: 'CPill', find: tag('Tag') }
const src = (name: string, text: string) => ({ name, text })

describe('tag()', () => {
  const find = tag('Tag', 'Calendar')

  it('finds opening tags in the template, by line', () => {
    const text =
      '<template>\n  <div>\n    <Tag value="x" />\n    <Calendar\n      v-model="d"/>\n  </div>\n</template>'
    expect(find(text)).toEqual([3, 4])
  })

  it('ignores longer names, comments and script', () => {
    const text =
      '<template>\n  <TagInput />\n  <!-- <Tag /> -->\n  <CalendarBlock />\n</template>\n<script>\nconst t = "<Tag>"\n</script>'
    expect(find(text)).toEqual([])
  })
})

describe('classToken()', () => {
  const find = classToken('truncate')

  it('finds the class in static and bound attributes', () => {
    const text =
      '<template>\n  <span class="min-w-0 truncate" />\n  <span :class="[\'truncate\', x]" />\n  <span :class="{ truncate: wide }" />\n</template>'
    expect(find(text)).toEqual([2, 3, 4])
  })

  it('ignores lookalike classes and prose', () => {
    const text =
      '<template>\n  <span class="text-truncate truncate-2" />\n  <p>we truncate nothing</p>\n</template>'
    expect(find(text)).toEqual([])
  })
})

describe('classToken() with several classes', () => {
  it('needs all of them on one element', () => {
    const find = classToken('italic', 'text-muted-color')
    const text =
      '<template>\n  <p class="italic text-muted-color p-3" />\n  <p class="italic" />\n  <p class="text-muted-color" />\n</template>'
    expect(find(text)).toEqual([2])
  })
})

describe('pattern()', () => {
  it('reads the whole file, script included', () => {
    const find = pattern(/window\.confirm\(/)
    expect(find('<script>\nconst a = 1\nwindow.confirm(t)\n</script>')).toEqual([3])
  })
})

describe('a rule’s file kinds', () => {
  it('reads templates only unless the rule names more', () => {
    const scripted: Rule = { id: 'c', what: 'confirm', use: 'x', find: pattern(/confirm\(/) }
    const js = [src('a.js', 'confirm(1)')]
    expect(offences(js, scripted)).toEqual({})
    expect(offences(js, { ...scripted, exts: ['.js'] })).toEqual({ 'a.js': [1] })
  })
})

describe('check()', () => {
  const sources = [
    src('A.vue', '<template><Tag /><Tag /></template>'),
    src('B.vue', '<template><Tag /></template>'),
  ]

  it('passes when the tree matches the allowlist', () => {
    expect(check(sources, rule, { tag: { 'A.vue': 2, 'B.vue': 1 } })).toEqual({
      added: [],
      stale: [],
    })
  })

  it('fails a file that is not allowlisted, or exceeds its count', () => {
    const { added } = check(sources, rule, { tag: { 'A.vue': 1 } })
    expect(added).toEqual(['A.vue:1, 1 — use CPill', 'B.vue:1 — use CPill'])
  })

  it('fails an allowlisted count the file no longer reaches', () => {
    const { stale } = check(sources, rule, { tag: { 'A.vue': 2, 'B.vue': 1, 'C.vue': 1 } })
    expect(stale).toEqual(['C.vue: allowed 1 → found 0; lower it'])
  })

  it('skips the rule’s sanctioned wrappers', () => {
    const wrapped = { ...rule, wrappers: ['input/CPillish.vue'] }
    const found = offences(
      [src('components/input/CPillish.vue', '<template><Tag /></template>')],
      wrapped,
    )
    expect(found).toEqual({})
  })
})
