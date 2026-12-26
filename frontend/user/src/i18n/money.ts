import i18n from './index'
import { moneyText } from '../utils/moneyText'

/** 按当前界面语言展示金额 */
export const formatMoneyText = (amount: string | number, currency: unknown): string =>
    moneyText(amount, currency, String(i18n.global.locale.value))
