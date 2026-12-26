/** 去掉 0/O、1/I/L 等容易看错的字符 */
const ALPHABET = '23456789ABCDEFGHJKMNPQRSTUVWXYZ'
const LENGTH = 10

/** 游客不用自己想密码：下单时自动生成查单码，作为订单密码提交 */
export const createGuestLookupCode = (): string => {
  const limit = 256 - (256 % ALPHABET.length)
  let code = ''
  while (code.length < LENGTH) {
    for (const byte of crypto.getRandomValues(new Uint8Array(LENGTH))) {
      // 丢弃超出整数倍的字节，保证每个字符概率相同
      if (byte < limit && code.length < LENGTH) code += ALPHABET[byte % ALPHABET.length]
    }
  }
  return code
}
