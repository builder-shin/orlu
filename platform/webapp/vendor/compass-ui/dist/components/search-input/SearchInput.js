import { jsx as t, jsxs as z } from "react/jsx-runtime";
import { forwardRef as P, useId as B, useRef as ee, useState as E, useCallback as n } from "react";
import { toKebab as se } from "../../utils/string.js";
import j from "../icon/Icon.js";
import __te from "@orlu/compass-icons/components/magnify.js";const te=__te&&__te.default?__te.default:__te;
import __ae from "@orlu/compass-icons/components/close-circle.js";const ae=__ae&&__ae.default?__ae.default:__ae;
import { mergeClassNames as ie } from "../../utils/props.js";
import s from "./SearchInput.module.scss.js";
const le = {
  small: "12",
  medium: "16",
  large: "20"
}, ce = {
  small: "12",
  medium: "16",
  large: "16"
}, _e = P(
  function({
    className: k = "",
    size: f = "medium",
    label: h,
    invalid: N = !1,
    onClear: p,
    clearLabel: A = "Clear search",
    clearButtonProps: i,
    id: M,
    value: _,
    defaultValue: b,
    placeholder: V,
    onFocus: u,
    onBlur: d,
    onChange: a,
    disabled: c,
    onKeyDown: m,
    ...F
  }, r) {
    const L = B(), g = M ?? L, I = ee(null), l = _ !== void 0, [O, C] = E(
      b ?? ""
    ), S = l ? _ : O, o = S != null && S !== "", [T, x] = E(!1), Z = T || o, U = n(
      (e) => {
        x(!0), u == null || u(e);
      },
      [u]
    ), $ = n(
      (e) => {
        x(!1), d == null || d(e);
      },
      [d]
    ), q = n(
      (e) => {
        l || C(e.target.value), a == null || a(e);
      },
      [l, a]
    ), w = n(
      (e) => {
        I.current = e, typeof r == "function" ? r(e) : r && (r.current = e);
      },
      [r]
    ), v = n(() => {
      var R;
      if (c) return;
      if (p) {
        p(), (R = I.current) == null || R.focus();
        return;
      }
      const e = I.current;
      e != null && (e.value = "", l || C(""), a == null || a({
        target: e,
        currentTarget: e
      }), e.focus());
    }, [c, l, a, p]), G = n(
      (e) => {
        m == null || m(e), !(e.defaultPrevented || c) && e.key === "Escape" && o && (e.preventDefault(), v());
      },
      [c, v, o, m]
    ), y = o && !c, H = s[`search-input--size-${se(f)}`], J = N ? s["search-input--invalid"] : "", Q = h != null && Z ? s["search-input--label-floated"] : "", W = s["search-input--has-leading-icon"], X = y ? s["search-input--has-trailing-icon"] : "", Y = le[f], D = ce[f], K = [
      s["search-input"],
      H,
      J,
      Q,
      W,
      X,
      k
    ].filter(Boolean).join(" ");
    return /* @__PURE__ */ t("div", { className: K, children: /* @__PURE__ */ z("div", { className: s["search-input__wrapper"], children: [
      h != null && /* @__PURE__ */ t("label", { className: s["search-input__label"], htmlFor: g, children: h }),
      /* @__PURE__ */ z("div", { className: s["search-input__inner"], children: [
        /* @__PURE__ */ t("span", { className: s["search-input__leading-icon"], "aria-hidden": !0, children: /* @__PURE__ */ t(j, { size: Y, glyph: /* @__PURE__ */ t(te, {}) }) }),
        /* @__PURE__ */ t(
          "input",
          {
            ref: w,
            id: g,
            type: "search",
            className: s["search-input__input"],
            value: l ? _ : void 0,
            defaultValue: l ? void 0 : b,
            placeholder: V,
            disabled: c,
            onFocus: U,
            onBlur: $,
            onChange: q,
            onKeyDown: G,
            "aria-invalid": N ? !0 : void 0,
            ...F
          }
        ),
        y && /* @__PURE__ */ t("span", { className: s["search-input__trailing-icon"], children: /* @__PURE__ */ t(
          "button",
          {
            ...i,
            type: "button",
            className: ie(
              s["search-input__clear-button"],
              i == null ? void 0 : i.className
            ),
            onClick: v,
            "aria-label": A,
            tabIndex: (i == null ? void 0 : i.tabIndex) ?? -1,
            children: /* @__PURE__ */ t(j, { size: D, glyph: /* @__PURE__ */ t(ae, {}) })
          }
        ) })
      ] })
    ] }) });
  }
);
export {
  _e as default
};
//# sourceMappingURL=SearchInput.js.map
