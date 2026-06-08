import { describe, expect, it } from 'vitest'
import { asArray, asString, cn } from './utils'

describe('utils', () => {
  describe('asArray', () => {
    it('keeps array values as arrays', () => {
      expect(asArray(['土豆', '番茄'])).toEqual(['土豆', '番茄'])
    })

    it('parses JSON array strings for legacy cached data', () => {
      expect(asArray<string>('["鸡蛋","青椒"]')).toEqual(['鸡蛋', '青椒'])
    })

    it('falls back for invalid JSON or non-array JSON', () => {
      expect(asArray('not-json', ['fallback'])).toEqual(['fallback'])
      expect(asArray('{"name":"番茄"}', ['fallback'])).toEqual(['fallback'])
    })
  })

  describe('asString', () => {
    it('normalizes primitive setting values to strings', () => {
      expect(asString('hello')).toBe('hello')
      expect(asString(123)).toBe('123')
      expect(asString(false)).toBe('false')
    })

    it('returns fallback for unsupported values', () => {
      expect(asString(null, '默认值')).toBe('默认值')
      expect(asString({ value: 'x' }, '默认值')).toBe('默认值')
    })
  })

  describe('cn', () => {
    it('merges conditional classes and resolves Tailwind conflicts', () => {
      const hidden = false
      expect(cn('px-2', hidden && 'hidden', 'px-4', ['text-sm'])).toBe('px-4 text-sm')
    })
  })
})
