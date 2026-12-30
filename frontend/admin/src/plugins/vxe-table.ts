/**
 * VxeTable 全局配置
 * @see https://vxetable.cn/v4.6/@/table/start/install
 */

import VXETable from "vxe-table";
import { i18n } from "@/core/i18n";

export function configureVxeTable() {
  VXETable.setConfig({
    size: "medium",
    zIndex: 9999,
    version: 0,
    table: {
      showHeader: true,
      showOverflow: "title",
      showHeaderOverflow: "title",
      autoResize: true,
      border: "outer",
      get emptyText() {
        return i18n.global.t("common.table.noData");
      },
      rowConfig: {
        isHover: true,
        isCurrent: true,
        keyField: "_VXE_ID",
      },
      columnConfig: {
        resizable: false,
      },
      align: "center",
      headerAlign: "center",
      stripe: true,
    },
    pager: {
      perfect: false,
      pageSize: 10,
      pagerCount: 7,
      pageSizes: [10, 20, 50],
      layouts: [
        "Total",
        "PrevJump",
        "PrevPage",
        "Number",
        "NextPage",
        "NextJump",
        "Sizes",
        "FullJump",
      ],
    },
    modal: {
      minWidth: 500,
      minHeight: 400,
      lockView: true,
      mask: true,
      dblclickZoom: false,
      showTitleOverflow: true,
      transfer: true,
      draggable: false,
    },
  });
}
