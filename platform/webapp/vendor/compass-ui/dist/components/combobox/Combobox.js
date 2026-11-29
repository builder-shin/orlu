import { jsxs as M, jsx as s } from "react/jsx-runtime";
import { forwardRef as dr, useId as mr, useRef as te, useCallback as d, useState as V, useMemo as E, useEffect as we } from "react";
import __br from "@orlu/compass-icons/components/chevron-down.js";const br=__br&&__br.default?__br.default:__br;
import __vr from "@orlu/compass-icons/components/close-circle.js";const vr=__vr&&__vr.default?__vr.default:__vr;
import __hr from "@orlu/compass-icons/components/plus.js";const hr=__hr&&__hr.default?__hr.default:__hr;
import xr from "../chip/Chip.js";
import _r from "../chip/ChipGroup.js";
import le, { IconSlotContext as gr } from "../icon/Icon.js";
import Ae from "../menu-item/MenuItem.js";
import pr, { PopoverMenuScroll as yr } from "../popover-menu/PopoverMenu.js";
import kr from "../spinner/Spinner.js";
import Dr from "../user-avatar/UserAvatar.js";
import { useAnchoredPopupPortal as Nr } from "../../hooks/use-anchored-popup-portal.js";
import { useOutsideClose as wr } from "../../hooks/use-outside-close.js";
import { usePopoverTransition as Ar } from "../../hooks/use-popover-transition.js";
import { mergeClassNames as Mr } from "../../utils/props.js";
import { toKebab as Vr } from "../../utils/string.js";
import l from "./Combobox.module.scss.js";
const Me = 280, Er = {
  small: "small",
  medium: "medium",
  large: "large"
}, Rr = {
  small: "12",
  medium: "16",
  large: "16"
};
function Sr(t) {
  return typeof t == "string" ? `${t} selections` : "Selected";
}
function Ir(t) {
  return `Create "${t}"`;
}
function se(t) {
  return t.kind === "option" && t.option.disabled === !0;
}
function Lr(t, b) {
  return b ? t.label.toLowerCase().includes(b.toLowerCase()) : !0;
}
function Fr(t) {
  return t == null ? null : Array.isArray(t) ? t[0] ?? null : t === "" ? null : t;
}
function Cr(t) {
  return t == null ? [] : Array.isArray(t) ? t : t === "" ? [] : [t];
}
function Hr(t) {
  if (t.leadingVisual != null) return t.leadingVisual;
  if (t.leadingAvatar != null)
    return /* @__PURE__ */ s(
      Dr,
      {
        src: t.leadingAvatar.src,
        alt: t.leadingAvatar.alt,
        size: "24"
      }
    );
}
const ro = dr(function({
  options: b,
  multiple: o = !1,
  value: ae,
  defaultValue: ie,
  onChange: z,
  inputValue: Q,
  defaultInputValue: Ve = "",
  onInputChange: u,
  label: w,
  placeholder: Ee,
  leadingIcon: X,
  size: Z = "medium",
  invalid: ce = !1,
  disabled: _ = !1,
  filter: O = !0,
  emptyMessage: Re = "No results",
  loading: ue = !1,
  loadingMessage: Se = "Loading…",
  selectedOptions: D,
  creatable: R = !1,
  onCreateOption: q,
  formatCreateLabel: Ie = Ir,
  clearable: Le = !1,
  clearLabel: Fe = "Clear",
  clearButtonProps: g,
  selectionsLabel: Ce,
  listboxLabel: He = "Options",
  className: $e = "",
  id: ze,
  "aria-label": fe,
  portalContainer: Oe = null,
  zIndex: Te
}, S) {
  const Ue = mr(), W = ze ?? Ue, I = `${W}-listbox`, Y = te(null), de = te(null), N = te(null), je = d(
    (e) => {
      N.current = e, typeof S == "function" ? S(e) : S && (S.current = e);
    },
    [S]
  ), J = ae !== void 0, [Ke, Ge] = V(() => ie !== void 0 ? ie : o ? [] : null), B = J ? ae : Ke, v = o ? null : Fr(B), a = E(
    () => o ? Cr(B) : [],
    [o, B]
  ), m = Q !== void 0, [P, L] = V(Ve), [c, me] = V(!1), [Qe, be] = V(!1), [p, y] = V(-1), [T, F] = V(null), U = d(
    (e) => b.find((r) => r.value === e) ?? (D == null ? void 0 : D.find((r) => r.value === e)) ?? (R ? { value: e, label: e } : void 0),
    [b, D, R]
  ), j = E(
    () => v == null ? void 0 : U(v),
    [U, v]
  ), ee = m ? Q : o ? P : T !== null ? T : (j == null ? void 0 : j.label) ?? P, re = m ? Q : o ? P : T !== null ? T : "", C = d(
    (e) => {
      m || (L(e), o || F(e)), u == null || u(e);
    },
    [m, o, u]
  ), h = d(
    (e) => {
      J || Ge(e), z == null || z(e);
    },
    [J, z]
  ), ve = E(() => {
    if (O === !1) return b;
    const e = typeof O == "function" ? O : Lr;
    return b.filter((r) => e(r, re));
  }, [b, O, re]), H = R ? re.trim() : "", he = E(() => {
    if (H === "") return !1;
    const e = H.toLowerCase(), r = (f) => f.toLowerCase() === e;
    return [...b, ...D ?? []].some((f) => r(f.label) || r(f.value)) ? !1 : !(o ? a : v != null ? [v] : []).some(r);
  }, [
    H,
    b,
    D,
    o,
    a,
    v
  ]), i = E(
    () => [
      ...ve.map((e) => ({ kind: "option", option: e })),
      ...he ? [{ kind: "create", inputValue: H }] : []
    ],
    [ve, he, H]
  ), A = d(
    (e) => e.kind === "option" ? `${I}-option-${e.option.value}` : `${I}-create`,
    [I]
  ), { mounted: xe, visible: Xe } = Ar(c), {
    placement: Ze,
    maxHeight: qe,
    style: We,
    portalRef: _e,
    renderPortal: Ye
  } = Nr(de, xe, {
    preferredHeight: Me,
    maxHeightCap: Me,
    portalContainer: Oe,
    zIndex: Te
  }), k = d(() => {
    me(!1), y(-1), !o && !m && (F(null), L(""));
  }, [o, m]), $ = d(() => {
    _ || me(!0);
  }, [_]);
  wr(Y, c, k, _e), we(() => {
    c && y((e) => {
      if (i.length === 0) return -1;
      if (e >= 0 && e < i.length) return e;
      const r = i.findIndex(
        (n) => n.kind === "option" && (o ? a.includes(n.option.value) : n.option.value === v)
      );
      return r >= 0 ? r : 0;
    });
  }, [c, i, o, a, v]);
  const Je = d(
    (e) => o ? a.includes(e) : v === e,
    [o, a, v]
  ), oe = d(
    (e) => {
      var r;
      if (!e.disabled) {
        if (o) {
          const n = a.includes(e.value) ? a.filter((x) => x !== e.value) : [...a, e.value];
          h(n), C(""), k(), (r = N.current) == null || r.focus();
          return;
        }
        h(e.value), m ? u == null || u(e.label) : (L(""), F(null)), k();
      }
    },
    [
      o,
      a,
      h,
      C,
      m,
      u,
      k
    ]
  ), ne = d(
    (e) => {
      var r;
      if (q ? q(e) : h(o ? [...a, e] : e), o) {
        C(""), k(), (r = N.current) == null || r.focus();
        return;
      }
      m ? u == null || u(e) : (L(""), F(null)), k();
    },
    [
      q,
      o,
      a,
      h,
      C,
      m,
      u,
      k
    ]
  ), Be = d(
    (e) => {
      e.kind === "create" ? ne(e.inputValue) : oe(e.option);
    },
    [ne, oe]
  ), Pe = d(() => {
    var e;
    h(null), m ? u == null || u("") : (L(""), F(null)), (e = N.current) == null || e.focus();
  }, [h, m, u]), ge = d(
    (e) => {
      o && h(a.filter((r) => r !== e));
    },
    [o, a, h]
  ), pe = d(
    (e) => {
      const r = i.map((n, x) => ({ row: n, i: x })).filter(({ row: n }) => !se(n));
      if (r.length === 0) {
        y(-1);
        return;
      }
      y((n) => {
        const x = r.findIndex(({ i: G }) => G === n), f = x < 0 ? e > 0 ? 0 : r.length - 1 : (x + e + r.length) % r.length;
        return r[f].i;
      });
    },
    [i]
  );
  we(() => {
    var r, n;
    if (!c || p < 0) return;
    const e = i[p];
    e && ((n = (r = document.getElementById(A(e))) == null ? void 0 : r.scrollIntoView) == null || n.call(r, { block: "nearest" }));
  }, [c, p, i, A]);
  const er = (e) => {
    const r = e.target.value;
    C(r), c || $(), y(0);
  }, rr = () => {
    be(!0), $(), !o && !m && j && requestAnimationFrame(() => {
      var e;
      (e = N.current) == null || e.select();
    });
  }, ye = (e) => {
    var n;
    const r = e.relatedTarget;
    r && ((n = Y.current) != null && n.contains(r)) || be(!1);
  }, or = (e) => {
    if (!_)
      switch (e.key) {
        case "ArrowDown":
          e.preventDefault(), c ? pe(1) : $();
          break;
        case "ArrowUp":
          e.preventDefault(), c ? pe(-1) : $();
          break;
        case "Home":
          c && i.length > 0 && (e.preventDefault(), y(
            Math.max(
              0,
              i.findIndex((r) => !se(r))
            )
          ));
          break;
        case "End":
          if (c && i.length > 0) {
            e.preventDefault();
            for (let r = i.length - 1; r >= 0; r--)
              if (!se(i[r])) {
                y(r);
                break;
              }
          }
          break;
        case "Enter":
          c && p >= 0 && i[p] && (e.preventDefault(), Be(i[p]));
          break;
        case "Escape":
          c && (e.preventDefault(), k());
          break;
        case "Backspace":
          o && ee === "" && a.length > 0 && (e.preventDefault(), ge(a[a.length - 1]));
          break;
        case "Tab":
          k();
          break;
      }
  }, nr = (e) => {
    var r;
    _ || e.target.closest("[data-chip], [data-combobox-clear]") || (e.target !== N.current && (e.preventDefault(), (r = N.current) == null || r.focus()), c || $());
  }, ke = o ? a.length > 0 : v != null && v !== "", tr = ee.length > 0, lr = Le && !o && ke && !_, sr = Qe || c || ke || tr, De = p >= 0 ? i[p] : void 0, ar = De != null ? A(De) : void 0, K = E(() => {
    if (!o) return [];
    if (D == null) {
      const e = b.filter((n) => a.includes(n.value));
      if (!R) return e;
      const r = new Set(e.map((n) => n.value));
      return [
        ...e,
        ...a.filter((n) => !r.has(n)).map((n) => ({ value: n, label: n }))
      ];
    }
    return a.map(U).filter((e) => e != null);
  }, [
    o,
    D,
    b,
    a,
    R,
    U
  ]), ir = l[`combobox--size-${Vr(Z)}`], cr = o && K.length > 0, ur = [
    l.combobox,
    ir,
    ce ? l["combobox--invalid"] : "",
    w != null && sr ? l["combobox--label-floated"] : "",
    X != null ? l["combobox--has-leading-icon"] : "",
    cr ? l["combobox--has-chips"] : "",
    c ? l["combobox--open"] : "",
    _ ? l["combobox--disabled"] : "",
    $e
  ].filter(Boolean).join(" ");
  return /* @__PURE__ */ M("div", { className: ur, ref: Y, children: [
    /* @__PURE__ */ M("div", { className: l.combobox__wrapper, ref: de, children: [
      w != null && /* @__PURE__ */ s("label", { className: l.combobox__label, htmlFor: W, children: w }),
      /* @__PURE__ */ M(
        "div",
        {
          className: l.combobox__inner,
          onMouseDown: nr,
          children: [
            X != null && /* @__PURE__ */ s("span", { className: l["combobox__leading-icon"], "aria-hidden": !0, children: /* @__PURE__ */ s(gr.Provider, { value: { size: "16" }, children: X }) }),
            /* @__PURE__ */ M("div", { className: l.combobox__value, children: [
              o && K.length > 0 && /* @__PURE__ */ s(
                _r,
                {
                  "aria-label": Ce ?? Sr(w),
                  disabled: _,
                  children: K.map((e) => /* @__PURE__ */ s(
                    xr,
                    {
                      size: Er[Z],
                      leadingAvatar: e.leadingAvatar,
                      leadingIcon: e.leadingAvatar == null ? e.leadingVisual : void 0,
                      onRemove: _ ? void 0 : (r) => {
                        r.stopPropagation(), ge(e.value);
                      },
                      children: e.label
                    },
                    e.value
                  ))
                }
              ),
              /* @__PURE__ */ s(
                "input",
                {
                  ref: je,
                  id: W,
                  className: l.combobox__control,
                  type: "text",
                  role: "combobox",
                  autoComplete: "off",
                  spellCheck: !1,
                  disabled: _,
                  placeholder: o && K.length > 0 ? void 0 : Ee,
                  value: ee,
                  "aria-label": fe,
                  "aria-invalid": ce ? !0 : void 0,
                  "aria-expanded": c,
                  "aria-controls": I,
                  "aria-autocomplete": "list",
                  "aria-activedescendant": ar,
                  "aria-busy": ue || void 0,
                  onChange: er,
                  onFocus: rr,
                  onBlur: ye,
                  onKeyDown: or
                }
              )
            ] }),
            lr && /* @__PURE__ */ s(
              "button",
              {
                ...g,
                type: "button",
                className: Mr(
                  l.combobox__clear,
                  g == null ? void 0 : g.className
                ),
                "aria-label": Fe,
                "data-combobox-clear": "",
                onClick: Pe,
                onBlur: (e) => {
                  var r;
                  (r = g == null ? void 0 : g.onBlur) == null || r.call(g, e), ye(e);
                },
                children: /* @__PURE__ */ s(le, { size: Rr[Z], glyph: /* @__PURE__ */ s(vr, {}) })
              }
            ),
            /* @__PURE__ */ s("span", { className: l["combobox__trailing-icon"], "aria-hidden": !0, children: /* @__PURE__ */ s(le, { size: "12", glyph: /* @__PURE__ */ s(br, {}) }) })
          ]
        }
      )
    ] }),
    xe && Ye(
      /* @__PURE__ */ s(
        "div",
        {
          ref: _e,
          className: [
            l.combobox__popup,
            Ze === "above" ? l["combobox__popup--above"] : "",
            Xe ? l["combobox__popup--visible"] : ""
          ].filter(Boolean).join(" "),
          style: We,
          children: /* @__PURE__ */ s(pr, { className: l.combobox__menu, children: /* @__PURE__ */ M(yr, { maxHeight: qe, children: [
            i.length > 0 && /* @__PURE__ */ s(
              "ul",
              {
                id: I,
                className: l.combobox__list,
                role: "listbox",
                "aria-multiselectable": o || void 0,
                "aria-label": typeof w == "string" ? w : fe ?? He,
                children: i.map((e, r) => {
                  const n = r === p, x = (fr) => {
                    fr.preventDefault();
                  };
                  if (e.kind === "create")
                    return /* @__PURE__ */ s(
                      "li",
                      {
                        className: l.combobox__option,
                        role: "presentation",
                        children: /* @__PURE__ */ s(
                          Ae,
                          {
                            id: A(e),
                            role: "option",
                            label: Ie(e.inputValue),
                            leadingVisual: /* @__PURE__ */ s(le, { glyph: /* @__PURE__ */ s(hr, {}) }),
                            active: n,
                            "aria-selected": !1,
                            onMouseDown: x,
                            onMouseEnter: () => y(r),
                            onClick: () => ne(e.inputValue)
                          }
                        )
                      },
                      A(e)
                    );
                  const { option: f } = e, G = Je(f.value), Ne = Hr(f);
                  return /* @__PURE__ */ s(
                    "li",
                    {
                      className: l.combobox__option,
                      role: "presentation",
                      children: /* @__PURE__ */ s(
                        Ae,
                        {
                          id: A(e),
                          role: "option",
                          label: f.label,
                          secondaryLabel: f.secondaryLabel,
                          leadingElement: Ne != null,
                          leadingVisual: Ne,
                          trailingElement: G,
                          active: n,
                          disabled: f.disabled,
                          "aria-selected": G,
                          onMouseDown: x,
                          onMouseEnter: () => y(r),
                          onClick: () => oe(f)
                        }
                      )
                    },
                    f.value
                  );
                })
              }
            ),
            ue ? /* @__PURE__ */ M("div", { className: l.combobox__loading, role: "status", children: [
              /* @__PURE__ */ s(kr, { size: "16", "aria-hidden": !0 }),
              /* @__PURE__ */ s("span", { children: Se })
            ] }) : i.length === 0 && /* @__PURE__ */ s("p", { className: l.combobox__empty, children: Re })
          ] }) })
        }
      )
    )
  ] });
});
export {
  ro as default
};
//# sourceMappingURL=Combobox.js.map
