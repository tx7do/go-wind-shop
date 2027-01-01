export type Locale =
  | "zh-CN"
  | "zh-TW"
  | "en-US"
  | "ja-JP"
  | "ko-KR"
  | "es-ES"
  | "fr-FR"
  | "ar-SA"
  | "de-DE"
  | "pt-BR"
  | "ru-RU"
  | "vi-VN"
  | "th-TH"
  | "id-ID";

export const messages: Record<Locale, Record<string, string>> = {
  "zh-CN": {
    cancel: "取消",
    collapse: "收起",
    confirm: "确认",
    expand: "展开",
    reset: "重置",
    submit: "提交",
  },
  "zh-TW": {
    cancel: "取消",
    collapse: "收起",
    confirm: "確認",
    expand: "展開",
    reset: "重置",
    submit: "提交",
  },
  "en-US": {
    cancel: "Cancel",
    collapse: "Collapse",
    confirm: "Confirm",
    expand: "Expand",
    reset: "Reset",
    submit: "Submit",
  },
  "ja-JP": {
    cancel: "キャンセル",
    collapse: "折りたたむ",
    confirm: "確認",
    expand: "展開",
    reset: "リセット",
    submit: "送信",
  },
  "ko-KR": {
    cancel: "취소",
    collapse: "접기",
    confirm: "확인",
    expand: "펼치기",
    reset: "초기화",
    submit: "제출",
  },
  "es-ES": {
    cancel: "Cancelar",
    collapse: "Contraer",
    confirm: "Confirmar",
    expand: "Expandir",
    reset: "Restablecer",
    submit: "Enviar",
  },
  "fr-FR": {
    cancel: "Annuler",
    collapse: "Réduire",
    confirm: "Confirmer",
    expand: "Développer",
    reset: "Réinitialiser",
    submit: "Soumettre",
  },
  "ar-SA": {
    cancel: "إلغاء",
    collapse: "طي",
    confirm: "تأكيد",
    expand: "توسيع",
    reset: "إعادة تعيين",
    submit: "إرسال",
  },
  "de-DE": {
    cancel: "Abbrechen",
    collapse: "Einklappen",
    confirm: "Bestätigen",
    expand: "Ausklappen",
    reset: "Zurücksetzen",
    submit: "Absenden",
  },
  "pt-BR": {
    cancel: "Cancelar",
    collapse: "Recolher",
    confirm: "Confirmar",
    expand: "Expandir",
    reset: "Redefinir",
    submit: "Enviar",
  },
  "ru-RU": {
    cancel: "Отмена",
    collapse: "Свернуть",
    confirm: "Подтвердить",
    expand: "Развернуть",
    reset: "Сбросить",
    submit: "Отправить",
  },
  "vi-VN": {
    cancel: "Hủy",
    collapse: "Thu gọn",
    confirm: "Xác nhận",
    expand: "Mở rộng",
    reset: "Đặt lại",
    submit: "Gửi",
  },
  "th-TH": {
    cancel: "ยกเลิก",
    collapse: "ย่อ",
    confirm: "ยืนยัน",
    expand: "ขยาย",
    reset: "รีเซ็ต",
    submit: "ส่ง",
  },
  "id-ID": {
    cancel: "Batal",
    collapse: "Ciutkan",
    confirm: "Konfirmasi",
    expand: "Perluas",
    reset: "Reset",
    submit: "Kirim",
  },
};

export const getMessages = (locale: Locale) => messages[locale];
