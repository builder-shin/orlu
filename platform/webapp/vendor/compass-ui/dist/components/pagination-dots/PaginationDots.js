import { jsx as n } from "react/jsx-runtime";
import t from "./PaginationDots.module.scss.js";
const y = (i) => `Page ${i}`;
function z({
  pages: i,
  activePage: e,
  orientation: l = "horizontal",
  dotStyle: s = "default",
  onPageChange: o,
  className: c = "",
  label: d = "Pages",
  formatPageLabel: p = y
}) {
  const m = l === "vertical", f = s === "inverted", u = s === "on-primary", v = m ? t["pagination-dots--vertical"] : t["pagination-dots--horizontal"], b = f ? t["pagination-dots--inverted"] : u ? t["pagination-dots--on-primary"] : "";
  return /* @__PURE__ */ n(
    "div",
    {
      className: [
        t["pagination-dots"],
        v,
        b,
        c
      ].filter(Boolean).join(" "),
      role: "tablist",
      "aria-label": d,
      children: Array.from({ length: i }, (j, _) => {
        const a = _ + 1, r = a === e, g = [
          t["pagination-dots__dot"],
          r ? t["pagination-dots__dot--active"] : ""
        ].filter(Boolean).join(" ");
        return /* @__PURE__ */ n(
          "button",
          {
            type: "button",
            role: "tab",
            "aria-selected": r,
            "aria-label": p(a),
            className: t["pagination-dots__item"],
            onClick: () => o == null ? void 0 : o(a),
            children: /* @__PURE__ */ n("span", { className: g })
          },
          a
        );
      })
    }
  );
}
export {
  z as default
};
//# sourceMappingURL=PaginationDots.js.map
