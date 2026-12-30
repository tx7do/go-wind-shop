import { i18n } from "@/core/i18n";

export interface CurrencyOption {
  value: string;
  readonly label: string;
  readonly name: string;
  symbol: string;
}

function createCurrencyOption(value: string, symbol: string): CurrencyOption {
  return {
    value,
    symbol,
    get name() {
      return i18n.global.t(`common.currency.${value}`);
    },
    get label() {
      return `${value} · ${i18n.global.t(`common.currency.${value}`)}`;
    },
  };
}

/**
 * 常用国际货币选项（ISO 4217），供币种筛选与表单下拉复用
 */
export const CURRENCY_OPTIONS: CurrencyOption[] = [
  createCurrencyOption("CNY", "¥"),
  createCurrencyOption("USD", "$"),
  createCurrencyOption("EUR", "€"),
  createCurrencyOption("GBP", "£"),
  createCurrencyOption("JPY", "¥"),
  createCurrencyOption("HKD", "HK$"),
  createCurrencyOption("TWD", "NT$"),
  createCurrencyOption("MOP", "MOP$"),
  createCurrencyOption("KRW", "₩"),
  createCurrencyOption("SGD", "S$"),
  createCurrencyOption("AUD", "A$"),
  createCurrencyOption("CAD", "C$"),
  createCurrencyOption("NZD", "NZ$"),
  createCurrencyOption("CHF", "CHF"),
  createCurrencyOption("MYR", "RM"),
  createCurrencyOption("THB", "฿"),
  createCurrencyOption("VND", "₫"),
  createCurrencyOption("IDR", "Rp"),
  createCurrencyOption("PHP", "₱"),
  createCurrencyOption("INR", "₹"),
  createCurrencyOption("AED", "AED"),
  createCurrencyOption("SAR", "SAR"),
  createCurrencyOption("RUB", "₽"),
  createCurrencyOption("TRY", "₺"),
  createCurrencyOption("BRL", "R$"),
  createCurrencyOption("MXN", "MX$"),
  createCurrencyOption("ZAR", "R"),
  createCurrencyOption("SEK", "kr"),
  createCurrencyOption("NOK", "kr"),
  createCurrencyOption("DKK", "kr"),
  createCurrencyOption("PLN", "zł"),
  createCurrencyOption("CZK", "Kč"),
  createCurrencyOption("HUF", "Ft"),
  createCurrencyOption("ILS", "₪"),
];
