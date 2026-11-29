import { jsxs as P, jsx as r } from "react/jsx-runtime";
import { useRef as A, useState as R, useEffect as C, createElement as F } from "react";
import { toKebab as I } from "../../utils/string.js";
import t from "./Tabs.module.scss.js";
function M({
  tabs: c,
  activeKey: n,
  onChange: f,
  className: h = "",
  controls: b,
  unreadLabel: N = "Unread",
  appearance: p = "default",
  ...x
}) {
  const g = [
    t.tabs,
    p !== "default" ? t[`tabs--appearance-${I(p)}`] : "",
    h
  ].filter(Boolean).join(" "), m = A([]), [_, u] = R(n);
  C(() => {
    u(n);
  }, [n]);
  const B = c.map((e) => e.key), o = c.filter((e) => !e.disabled).map((e) => e.key), j = o.includes(_) ? _ : o.includes(n) ? n : o[0], d = (e) => {
    var s;
    u(e);
    const a = B.indexOf(e);
    (s = m.current[a]) == null || s.focus();
  }, w = (e, a) => {
    const s = o.length;
    if (s === 0) return;
    const l = o.indexOf(a);
    e.key === "ArrowRight" ? (e.preventDefault(), d(o[(l + 1) % s])) : e.key === "ArrowLeft" ? (e.preventDefault(), d(
      o[l < 0 ? s - 1 : (l - 1 + s) % s]
    )) : e.key === "Home" ? (e.preventDefault(), d(o[0])) : e.key === "End" ? (e.preventDefault(), d(o[s - 1])) : (e.key === "Enter" || e.key === " ") && (e.preventDefault(), l >= 0 && f(a));
  };
  return /* @__PURE__ */ P("div", { ...x, className: g, children: [
    /* @__PURE__ */ r("div", { className: t["tabs__tab-list"], role: "tablist", children: c.map((e, a) => {
      var y, k, D;
      const s = e.key === n, l = e.disabled === !0, E = [
        t.tabs__tab,
        s ? t["tabs__tab--active"] : "",
        l ? t["tabs__tab--disabled"] : "",
        (y = e.buttonProps) == null ? void 0 : y.className
      ].filter(Boolean).join(" ");
      return /* @__PURE__ */ F(
        "button",
        {
          ...e.buttonProps,
          key: e.key,
          ref: (i) => {
            m.current[a] = i;
          },
          id: e.id ?? ((k = e.buttonProps) == null ? void 0 : k.id),
          role: "tab",
          type: "button",
          tabIndex: j === e.key ? 0 : -1,
          "aria-selected": s,
          "aria-controls": e.panelId,
          "aria-disabled": l || void 0,
          title: e.title ?? ((D = e.buttonProps) == null ? void 0 : D.title),
          className: E,
          onMouseDown: l ? (i) => i.preventDefault() : void 0,
          onClick: () => {
            l || (u(e.key), f(e.key));
          },
          onKeyDown: (i) => w(i, e.key)
        },
        /* @__PURE__ */ r("span", { className: t["tabs__tab-label"], children: e.label }),
        e.countBadge != null && /* @__PURE__ */ r(
          "span",
          {
            className: [
              t["tabs__count-badge"],
              s ? t["tabs__count-badge--active"] : ""
            ].filter(Boolean).join(" "),
            children: e.countBadge
          }
        ),
        e.unreadBadge && !s && /* @__PURE__ */ r("span", { className: t["tabs__unread-badge"], children: /* @__PURE__ */ r("span", { className: t["tabs__unread-label"], children: N }) })
      );
    }) }),
    b != null && /* @__PURE__ */ r("div", { className: t.tabs__controls, children: b })
  ] });
}
export {
  M as default
};
//# sourceMappingURL=Tabs.js.map
