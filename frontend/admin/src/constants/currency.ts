export interface CurrencyOption {
  value: string;
  label: string;
  name: string;
  symbol: string;
}

/**
 * 常用国际货币选项（ISO 4217），供币种筛选与表单下拉复用
 */
export const CURRENCY_OPTIONS: CurrencyOption[] = [
  { value: "CNY", name: "人民币", symbol: "¥", label: "CNY · 人民币" },
  { value: "USD", name: "美元", symbol: "$", label: "USD · 美元" },
  { value: "EUR", name: "欧元", symbol: "€", label: "EUR · 欧元" },
  { value: "GBP", name: "英镑", symbol: "£", label: "GBP · 英镑" },
  { value: "JPY", name: "日元", symbol: "¥", label: "JPY · 日元" },
  { value: "HKD", name: "港币", symbol: "HK$", label: "HKD · 港币" },
  { value: "TWD", name: "新台币", symbol: "NT$", label: "TWD · 新台币" },
  { value: "MOP", name: "澳门元", symbol: "MOP$", label: "MOP · 澳门元" },
  { value: "KRW", name: "韩元", symbol: "₩", label: "KRW · 韩元" },
  { value: "SGD", name: "新加坡元", symbol: "S$", label: "SGD · 新加坡元" },
  { value: "AUD", name: "澳元", symbol: "A$", label: "AUD · 澳元" },
  { value: "CAD", name: "加元", symbol: "C$", label: "CAD · 加元" },
  { value: "NZD", name: "新西兰元", symbol: "NZ$", label: "NZD · 新西兰元" },
  { value: "CHF", name: "瑞士法郎", symbol: "CHF", label: "CHF · 瑞士法郎" },
  { value: "MYR", name: "马来西亚林吉特", symbol: "RM", label: "MYR · 马来西亚林吉特" },
  { value: "THB", name: "泰铢", symbol: "฿", label: "THB · 泰铢" },
  { value: "VND", name: "越南盾", symbol: "₫", label: "VND · 越南盾" },
  { value: "IDR", name: "印尼盾", symbol: "Rp", label: "IDR · 印尼盾" },
  { value: "PHP", name: "菲律宾比索", symbol: "₱", label: "PHP · 菲律宾比索" },
  { value: "INR", name: "印度卢比", symbol: "₹", label: "INR · 印度卢比" },
  { value: "AED", name: "阿联酋迪拉姆", symbol: "AED", label: "AED · 阿联酋迪拉姆" },
  { value: "SAR", name: "沙特里亚尔", symbol: "SAR", label: "SAR · 沙特里亚尔" },
  { value: "RUB", name: "俄罗斯卢布", symbol: "₽", label: "RUB · 俄罗斯卢布" },
  { value: "TRY", name: "土耳其里拉", symbol: "₺", label: "TRY · 土耳其里拉" },
  { value: "BRL", name: "巴西雷亚尔", symbol: "R$", label: "BRL · 巴西雷亚尔" },
  { value: "MXN", name: "墨西哥比索", symbol: "MX$", label: "MXN · 墨西哥比索" },
  { value: "ZAR", name: "南非兰特", symbol: "R", label: "ZAR · 南非兰特" },
  { value: "SEK", name: "瑞典克朗", symbol: "kr", label: "SEK · 瑞典克朗" },
  { value: "NOK", name: "挪威克朗", symbol: "kr", label: "NOK · 挪威克朗" },
  { value: "DKK", name: "丹麦克朗", symbol: "kr", label: "DKK · 丹麦克朗" },
  { value: "PLN", name: "波兰兹罗提", symbol: "zł", label: "PLN · 波兰兹罗提" },
  { value: "CZK", name: "捷克克朗", symbol: "Kč", label: "CZK · 捷克克朗" },
  { value: "HUF", name: "匈牙利福林", symbol: "Ft", label: "HUF · 匈牙利福林" },
  { value: "ILS", name: "以色列新谢克尔", symbol: "₪", label: "ILS · 以色列新谢克尔" },
];
