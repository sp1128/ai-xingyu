import test from 'node:test'
import assert from 'node:assert/strict'
import {
  autoLoginReturnPath, buildPeerBridgeURL, hasLoginHint, resolveHintDomain, safeReturnPath,
} from '../src/utils/xingyuBridge.ts'

test('return path only accepts in-site paths', () => {
  assert.equal(safeReturnPath('/products/a?x=1#b'), '/products/a?x=1#b')
  for (const bad of ['', undefined, 'https://evil.com', '//evil.com', '/\\evil.com', 'javascript:alert(1)', '/a\nb']) {
    assert.equal(safeReturnPath(bad, '/me'), '/me')
  }
})

test('bridge url asks the peer to come back with a ticket', () => {
  assert.equal(
    buildPeerBridgeURL('https://xingyu350.com/', '/me/orders?a=1&b=2'),
    'https://xingyu350.com/?sso=ai&redirect=%2Fme%2Forders%3Fa%3D1%26b%3D2',
  )
  assert.equal(new URL(buildPeerBridgeURL('https://xingyu350.com/', '//evil.com', true)).search, '?sso=ai&redirect=%2F&silent=1')
  assert.equal(buildPeerBridgeURL('javascript:alert(1)', '/'), '')
})

test('login hint is shared only between parent domain and its subdomain', () => {
  assert.equal(resolveHintDomain('https://xingyu350.com/', 'ai.xingyu350.com'), 'xingyu350.com')
  assert.equal(resolveHintDomain('https://xingyu350.com/', 'evilxingyu350.com'), '')
  assert.equal(resolveHintDomain('https://xingyu350.com/', 'other.com'), '')
  assert.equal(resolveHintDomain('', 'ai.xingyu350.com'), '')
})

test('login hint cookie is matched exactly', () => {
  assert.equal(hasLoginHint('a=1; xingyu_main_login=1', 'xingyu_main_login'), true)
  assert.equal(hasLoginHint('xingyu_main_login=', 'xingyu_main_login'), false)
  assert.equal(hasLoginHint('x_xingyu_main_login=1', 'xingyu_main_login'), false)
})

test('auto login skips auth callbacks and keeps the page being visited', () => {
  assert.equal(autoLoginReturnPath('/products', '/products?q=1', undefined), '/products?q=1')
  assert.equal(autoLoginReturnPath('/auth/login', '/auth/login?redirect=/cart', '/cart'), '/cart')
  assert.equal(autoLoginReturnPath('/auth/login', '/auth/login', undefined), '/me/orders')
  assert.equal(autoLoginReturnPath('/auth/xingyu/callback', '/auth/xingyu/callback?ticket=x', undefined), '')
})
