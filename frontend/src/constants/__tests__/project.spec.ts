import { describe, expect, it } from 'vitest'

const sources = import.meta.glob(
  ['../../views/HomeView.vue', '../../views/KeyUsageView.vue', '../../components/layout/UserMenu.vue'],
  { query: '?raw', import: 'default', eager: true }
) as Record<string, string>

describe('repository entry removal', () => {
  it('does not expose a source repository in public pages or the user menu', () => {
    expect(Object.keys(sources)).toHaveLength(3)
    for (const [path, source] of Object.entries(sources)) {
      expect(source, path).not.toContain('githubUrl')
      expect(source, path).not.toContain('PROJECT_GITHUB_URL')
      expect(source, path).not.toContain('i-lucide-github')
    }
  })
})
