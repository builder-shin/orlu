import { jsxs as m, jsx as l } from "react/jsx-runtime";
import { forwardRef as Z, useId as B, useRef as L, useCallback as r, useState as C } from "react";
import { IconSlotContext as I } from "../icon/Icon.js";
import { toKebab as tt } from "../../utils/string.js";
import t from "./TextInput.module.scss.js";
const ct = Z(
  function({
    className: R = "",
    size: T = "medium",
    label: d,
    leadingIcon: p,
    trailingIcon: f,
    invalid: x = !1,
    maxLength: i,
    showCharacterCount: _ = !1,
    id: V,
    value: v,
    defaultValue: h,
    placeholder: S,
    onFocus: a,
    onBlur: c,
    onChange: o,
    disabled: $,
    readOnly: g,
    "aria-describedby": k,
    ...w
  }, n) {
    const F = B(), b = V ?? F, N = L(null), K = r(
      (e) => {
        if (N.current = e, typeof n == "function") {
          const z = n(e);
          return () => {
            N.current = null, typeof z == "function" && z();
          };
        }
        n && (n.current = e);
      },
      [n]
    ), s = v !== void 0, [U, q] = C(
      h ?? ""
    ), u = s ? v : U, A = u != null && u !== "", [D, y] = C(!1), E = D || A, G = r(
      (e) => {
        y(!0), a == null || a(e);
      },
      [a]
    ), H = r(
      (e) => {
        y(!1), c == null || c(e);
      },
      [c]
    ), J = r(
      (e) => {
        s || q(e.target.value), o == null || o(e);
      },
      [s, o]
    ), M = t[`text-input--size-${tt(T)}`], O = x ? t["text-input--invalid"] : "", P = d != null && E ? t["text-input--label-floated"] : "", Q = p != null ? t["text-input--has-leading-icon"] : "", W = f != null ? t["text-input--has-trailing-icon"] : "", X = [
      t["text-input"],
      M,
      O,
      P,
      Q,
      W,
      R
    ].filter(Boolean).join(" "), Y = typeof u == "string" ? u.length : 0, j = _ && i != null ? `${b}-counter` : void 0;
    return /* @__PURE__ */ m("div", { className: X, children: [
      /* @__PURE__ */ l("div", { className: t["text-input__wrapper"], children: /* @__PURE__ */ m("label", { className: t["text-input__inner"], children: [
        d != null && /* @__PURE__ */ l("span", { className: t["text-input__label"], children: d }),
        p != null && /* @__PURE__ */ l("span", { className: t["text-input__leading-icon"], children: /* @__PURE__ */ l(I.Provider, { value: { size: "16" }, children: p }) }),
        /* @__PURE__ */ l(
          "input",
          {
            ref: K,
            id: b,
            className: t["text-input__input"],
            value: s ? v : void 0,
            defaultValue: s ? void 0 : h,
            placeholder: S,
            maxLength: i,
            disabled: $,
            readOnly: g,
            "aria-invalid": x ? !0 : void 0,
            "aria-describedby": [k, j].filter(Boolean).join(" ") || void 0,
            onFocus: G,
            onBlur: H,
            onChange: J,
            ...w
          }
        ),
        f != null && /* @__PURE__ */ l("span", { className: t["text-input__trailing-icon"], children: /* @__PURE__ */ l(I.Provider, { value: { size: "16" }, children: f }) })
      ] }) }),
      _ && i != null && /* @__PURE__ */ m(
        "div",
        {
          id: j,
          className: t["text-input__counter"],
          "aria-live": "polite",
          children: [
            Y,
            " / ",
            i
          ]
        }
      )
    ] });
  }
);
export {
  ct as default
};
//# sourceMappingURL=TextInput.js.map
