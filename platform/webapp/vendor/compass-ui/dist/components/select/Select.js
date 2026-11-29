import { jsxs as S, jsx as r } from "react/jsx-runtime";
import { forwardRef as ye, useId as Ie, useRef as V, useCallback as _, useState as I, useMemo as X, useEffect as q } from "react";
import __we from "@orlu/compass-icons/components/chevron-down.js";const we=__we&&__we.default?__we.default:__we;
import De, { IconSlotContext as Pe } from "../icon/Icon.js";
import ke from "../menu-item/MenuItem.js";
import Ne, { PopoverMenuScroll as Ee } from "../popover-menu/PopoverMenu.js";
import { useAnchoredPopupPortal as Se } from "../../hooks/use-anchored-popup-portal.js";
import { useOutsideClose as Ve } from "../../hooks/use-outside-close.js";
import { usePopoverTransition as Me } from "../../hooks/use-popover-transition.js";
import { toKebab as Oe } from "../../utils/string.js";
import l from "./Select.module.scss.js";
const J = 280;
function Re({
  option: i,
  listboxId: p,
  selected: x,
  active: w,
  onSelect: m,
  onHover: D
}) {
  return /* @__PURE__ */ r("li", { className: l.select__option, role: "presentation", children: /* @__PURE__ */ r(
    ke,
    {
      id: `${p}-option-${i.value}`,
      role: "option",
      label: i.label,
      secondaryLabel: i.secondaryLabel,
      leadingElement: i.leadingVisual != null,
      leadingVisual: i.leadingVisual,
      trailingElement: x,
      active: w,
      disabled: i.disabled,
      "aria-selected": x,
      onMouseDown: (u) => u.preventDefault(),
      onMouseEnter: D,
      onPointerUp: () => {
        i.disabled || m(i);
      }
    }
  ) });
}
const Le = ye(function({
  options: p,
  value: x,
  defaultValue: w = "",
  onChange: m,
  placeholder: D,
  label: u,
  leadingIcon: P,
  size: Q = "medium",
  invalid: M = !1,
  disabled: v = !1,
  id: W,
  name: O,
  className: Y = "",
  "aria-label": R,
  listboxLabel: Z = "Options",
  portalContainer: ee = null,
  zIndex: te
}, g) {
  const le = Ie(), k = W ?? le, b = `${k}-listbox`, $ = V(null), H = V(null), A = V(null), ne = _(
    (e) => {
      A.current = e, typeof g == "function" ? g(e) : g && (g.current = e);
    },
    [g]
  ), N = x !== void 0, [se, oe] = I(w), d = N ? x : se, [s, B] = I(!1), [re, j] = I(!1), [c, f] = I(-1), E = X(
    () => p.find((e) => e.value === d),
    [p, d]
  ), o = X(
    () => p.filter((e) => e.value !== ""),
    [p]
  ), C = d !== "", { mounted: F, visible: ae } = Me(s), {
    placement: ie,
    maxHeight: ce,
    style: ue,
    portalRef: z,
    renderPortal: de
  } = Se(H, F, {
    preferredHeight: J,
    maxHeightCap: J,
    portalContainer: ee,
    zIndex: te
  }), h = _(() => {
    B(!1), f(-1);
  }, []), y = _(() => {
    v || B(!0);
  }, [v]);
  Ve($, s, h, z), q(() => {
    s && f((e) => {
      if (o.length === 0) return -1;
      if (e >= 0 && e < o.length) return e;
      const t = o.findIndex((a) => a.value === d);
      if (t >= 0) return t;
      const n = o.findIndex((a) => !a.disabled);
      return n >= 0 ? n : 0;
    });
  }, [s, o, d]);
  const U = _(
    (e) => {
      N || oe(e), m == null || m(e);
    },
    [N, m]
  ), K = _(
    (e) => {
      var t;
      e.disabled || (U(e.value), h(), (t = A.current) == null || t.focus());
    },
    [U, h]
  ), T = _(
    (e) => {
      const t = o.map((n, a) => ({ o: n, i: a })).filter(({ o: n }) => !n.disabled);
      if (t.length === 0) {
        f(-1);
        return;
      }
      f((n) => {
        const a = t.findIndex(({ i: ge }) => ge === n), xe = a < 0 ? e > 0 ? 0 : t.length - 1 : (a + e + t.length) % t.length;
        return t[xe].i;
      });
    },
    [o]
  );
  q(() => {
    var n;
    if (!s || c < 0) return;
    const e = o[c];
    if (!e) return;
    const t = document.getElementById(`${b}-option-${e.value}`);
    (n = t == null ? void 0 : t.scrollIntoView) == null || n.call(t, { block: "nearest" });
  }, [s, c, o, b]);
  const fe = (e) => {
    var t;
    if (!v)
      switch (e.key) {
        case "ArrowDown":
          e.preventDefault(), s ? T(1) : y();
          break;
        case "ArrowUp":
          e.preventDefault(), s ? T(-1) : y();
          break;
        case "Home":
          if (s && o.length > 0) {
            e.preventDefault();
            const n = o.findIndex((a) => !a.disabled);
            f(n >= 0 ? n : 0);
          }
          break;
        case "End":
          if (s && o.length > 0) {
            e.preventDefault();
            for (let n = o.length - 1; n >= 0; n--)
              if (!((t = o[n]) != null && t.disabled)) {
                f(n);
                break;
              }
          }
          break;
        case "Enter":
        case " ":
          e.preventDefault(), s && c >= 0 && o[c] ? K(o[c]) : s || y();
          break;
        case "Escape":
          s && (e.preventDefault(), h());
          break;
        case "Tab":
          h();
          break;
      }
  }, pe = re || s || C, L = (E == null ? void 0 : E.label) ?? D ?? "", me = !C && L !== "", G = c >= 0 ? o[c] : void 0, ve = s && G != null ? `${b}-option-${G.value}` : void 0, be = l[`select--size-${Oe(Q)}`], he = [
    l.select,
    be,
    M ? l["select--invalid"] : "",
    u != null && pe ? l["select--label-floated"] : "",
    P != null ? l["select--has-leading-icon"] : "",
    s ? l["select--open"] : "",
    v ? l["select--disabled"] : "",
    Y
  ].filter(Boolean).join(" "), _e = [
    l.select__control,
    me ? l["select__control--placeholder"] : ""
  ].filter(Boolean).join(" ");
  return /* @__PURE__ */ S("div", { className: he, ref: $, children: [
    /* @__PURE__ */ S("div", { className: l.select__wrapper, ref: H, children: [
      u != null && /* @__PURE__ */ r("label", { className: l.select__label, htmlFor: k, children: u }),
      /* @__PURE__ */ S(
        "button",
        {
          ref: ne,
          id: k,
          type: "button",
          role: "combobox",
          className: _e,
          disabled: v,
          "aria-haspopup": "listbox",
          "aria-expanded": s,
          "aria-controls": b,
          "aria-activedescendant": ve,
          "aria-invalid": M ? !0 : void 0,
          "aria-label": R,
          onClick: () => s ? h() : y(),
          onFocus: () => j(!0),
          onBlur: () => j(!1),
          onKeyDown: fe,
          children: [
            P != null && /* @__PURE__ */ r("span", { className: l["select__leading-icon"], "aria-hidden": !0, children: /* @__PURE__ */ r(Pe.Provider, { value: { size: "16" }, children: P }) }),
            /* @__PURE__ */ r("span", { className: l.select__value, children: L }),
            /* @__PURE__ */ r("span", { className: l["select__trailing-icon"], "aria-hidden": !0, children: /* @__PURE__ */ r(De, { size: "12", glyph: /* @__PURE__ */ r(we, {}) }) })
          ]
        }
      )
    ] }),
    O != null && !v && /* @__PURE__ */ r("input", { type: "hidden", name: O, value: d }),
    F && de(
      /* @__PURE__ */ r(
        "div",
        {
          ref: z,
          className: [
            l.select__popup,
            ie === "above" ? l["select__popup--above"] : "",
            ae ? l["select__popup--visible"] : ""
          ].filter(Boolean).join(" "),
          style: ue,
          children: /* @__PURE__ */ r(Ne, { className: l.select__menu, children: /* @__PURE__ */ r(Ee, { maxHeight: ce, children: /* @__PURE__ */ r(
            "ul",
            {
              id: b,
              className: l.select__list,
              role: "listbox",
              "aria-label": typeof u == "string" ? u : R ?? Z,
              children: o.map((e, t) => /* @__PURE__ */ r(
                Re,
                {
                  option: e,
                  listboxId: b,
                  selected: e.value === d,
                  active: t === c,
                  onSelect: K,
                  onHover: () => f(t)
                },
                e.value
              ))
            }
          ) }) })
        }
      )
    )
  ] });
});
export {
  Le as default
};
//# sourceMappingURL=Select.js.map
