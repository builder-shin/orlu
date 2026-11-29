import { jsxs as i, jsx as l } from "react/jsx-runtime";
import { IconSlotContext as m } from "../icon/Icon.js";
import { ShortcutTagGroup as _ } from "../shortcut-tag/ShortcutTag.js";
import o from "./Tooltip.module.scss.js";
function v({
  label: r,
  arrow: s = "right",
  hint: t,
  shortcutKeys: a,
  icon: e,
  className: n = ""
}) {
  const c = o[`tooltip--arrow-${s.toLowerCase()}`] ?? "", p = [o.tooltip, c, n].filter(Boolean).join(" ");
  return /* @__PURE__ */ i("div", { className: p, children: [
    /* @__PURE__ */ i("div", { className: o.tooltip__container, children: [
      /* @__PURE__ */ i("div", { className: o.tooltip__content, children: [
        e != null && /* @__PURE__ */ l("span", { className: o.tooltip__icon, "aria-hidden": !0, children: /* @__PURE__ */ l(m.Provider, { value: { size: "16" }, children: e }) }),
        /* @__PURE__ */ l("span", { className: o.tooltip__label, children: r })
      ] }),
      a && a.length > 0 && /* @__PURE__ */ l("div", { className: o.tooltip__shortcuts, children: /* @__PURE__ */ l(
        _,
        {
          labels: a.map((d) => d.label),
          location: "tooltips",
          size: "small"
        }
      ) }),
      t != null && t !== "" ? /* @__PURE__ */ l("span", { className: o.tooltip__hint, children: t }) : null
    ] }),
    /* @__PURE__ */ l("div", { className: o.tooltip__arrow, "aria-hidden": !0 })
  ] });
}
export {
  v as default
};
//# sourceMappingURL=Tooltip.js.map
