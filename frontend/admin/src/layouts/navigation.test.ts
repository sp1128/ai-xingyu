import { describe, expect, it } from 'vitest'
import { findActiveNavPath, navGroups, primaryNavItems } from './navigation'

const items = [...primaryNavItems, ...navGroups.flatMap((group) => group.items)]

describe('后台导航', () => {
  it('同一个页面只出现一次', () => {
    const paths = items.map((item) => item.to)
    expect(new Set(paths).size).toBe(paths.length)
  })

  it('高亮最长匹配的导航项', () => {
    expect(findActiveNavPath('/', items)).toBe('/')
    expect(findActiveNavPath('/settings', items)).toBe('/settings')
    expect(findActiveNavPath('/settings/notifications', items)).toBe('/settings/notifications')
    expect(findActiveNavPath('/users/12', items)).toBe('/users')
    expect(findActiveNavPath('/user-prices', items)).toBe('/user-prices')
    expect(findActiveNavPath('/forbidden', items)).toBe('')
  })
})
