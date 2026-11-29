import { jsx as n, jsxs as r } from "react/jsx-runtime";
import C from "../button/Button.js";
import { toKebab as g } from "../../utils/string.js";
import v, { IconSlotContext as x } from "../icon/Icon.js";
import __N from "@orlu/compass-icons/components/chevron-down.js";const N=__N&&__N.default?__N.default:__N;
import o from "./Dropdown.module.scss.js";
function I({
  className: s = "",
  children: d,
  leadingIcon: a,
  padding: t = "tight",
  size: p = "medium",
  appearance: i = "default",
  isOpen: e = !1,
  disabled: l,
  type: c = "button",
  ...m
}) {
  const h = o[`dropdown--size-${g(p)}`], u = t === "compact" ? o["dropdown--padding-compact"] : "", w = i === "inverted" ? o["dropdown--appearance-inverted"] : "", f = e ? o["dropdown--open"] : "", _ = [
    o.dropdown,
    h,
    u,
    w,
    f,
    s
  ].filter(Boolean).join(" ");
  return /* @__PURE__ */ n(
    C,
    {
      className: _,
      emphasis: "quaternary",
      size: "medium",
      type: c,
      disabled: l,
      "aria-expanded": e,
      "aria-haspopup": "listbox",
      ...m,
      children: /* @__PURE__ */ r("span", { className: o.dropdown__trigger, children: [
        /* @__PURE__ */ r("span", { className: o.dropdown__content, children: [
          a != null && /* @__PURE__ */ n("span", { className: o["dropdown__leading-icon"], "aria-hidden": !0, children: /* @__PURE__ */ n(x.Provider, { value: { size: "16" }, children: a }) }),
          /* @__PURE__ */ n("span", { className: o.dropdown__label, children: d })
        ] }),
        /* @__PURE__ */ n("span", { className: o.dropdown__chevron, "aria-hidden": !0, children: /* @__PURE__ */ n(v, { size: "12", glyph: /* @__PURE__ */ n(N, {}) }) })
      ] })
    }
  );
}
export {
  I as default
};
//# sourceMappingURL=Dropdown.js.map
