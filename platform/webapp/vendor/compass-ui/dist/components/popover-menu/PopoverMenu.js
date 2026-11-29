import { jsx as t } from "react/jsx-runtime";
import { useRef as c, useEffect as _ } from "react";
import { usePopoverTransition as j } from "../../hooks/use-popover-transition.js";
import M from "../scrollbar/Scrollbar.js";
import n from "./PopoverMenu.module.scss.js";
function T({
  variant: o = "parent",
  open: e,
  onExited: r,
  children: l,
  className: m = "",
  ...v
}) {
  const { mounted: u, visible: f } = j(e ?? !0), i = e !== void 0, s = c(u), p = c(r);
  if (p.current = r, _(() => {
    var a;
    s.current && !u && i && ((a = p.current) == null || a.call(p)), s.current = u;
  }, [u, i]), i && !u) return null;
  const d = [
    n["popover-menu"],
    o === "child" ? n["popover-menu--child"] : n["popover-menu--parent"],
    i && n["popover-menu--transition"],
    i && f && n["popover-menu--visible"],
    m
  ].filter(Boolean).join(" ");
  return /* @__PURE__ */ t("div", { className: d, ...v, children: l });
}
function g({
  maxHeight: o,
  children: e,
  className: r = ""
}) {
  const l = typeof o == "number" ? `${o}px` : o;
  return /* @__PURE__ */ t(
    M,
    {
      className: [n["popover-menu__scroll"], r].filter(Boolean).join(" "),
      style: { maxHeight: l },
      children: e
    }
  );
}
function G({
  children: o,
  className: e = "",
  ...r
}) {
  return /* @__PURE__ */ t(
    "p",
    {
      className: [n["popover-menu__title"], e].filter(Boolean).join(" "),
      ...r,
      children: o
    }
  );
}
function S({
  children: o,
  className: e = "",
  ...r
}) {
  return /* @__PURE__ */ t(
    "div",
    {
      role: "group",
      className: [n["popover-menu__group"], e].filter(Boolean).join(" "),
      ...r,
      children: o
    }
  );
}
function h({
  children: o,
  className: e = "",
  ...r
}) {
  return /* @__PURE__ */ t(
    "p",
    {
      className: [n["popover-menu__group-title"], e].filter(Boolean).join(" "),
      ...r,
      children: o
    }
  );
}
function w({
  className: o = "",
  ...e
}) {
  return /* @__PURE__ */ t(
    "div",
    {
      className: [n["popover-menu__divider"], o].filter(Boolean).join(" "),
      role: "separator",
      ...e
    }
  );
}
export {
  w as PopoverMenuDivider,
  S as PopoverMenuGroup,
  h as PopoverMenuGroupTitle,
  g as PopoverMenuScroll,
  G as PopoverMenuTitle,
  T as default
};
//# sourceMappingURL=PopoverMenu.js.map
