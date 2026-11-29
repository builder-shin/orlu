"use strict";

Object.defineProperty(exports, "__esModule", {
  value: true
});
exports.default = exports.Provider = void 0;
exports.useManagedConfig = useManagedConfig;
exports.withManagedConfig = withManagedConfig;
var _react = _interopRequireWildcard(require("react"));
var _emm = _interopRequireDefault(require("./emm"));
var _jsxRuntime = require("react/jsx-runtime");
function _interopRequireDefault(e) { return e && e.__esModule ? e : { default: e }; }
function _interopRequireWildcard(e, t) { if ("function" == typeof WeakMap) var r = new WeakMap(), n = new WeakMap(); return (_interopRequireWildcard = function (e, t) { if (!t && e && e.__esModule) return e; var o, i, f = { __proto__: null, default: e }; if (null === e || "object" != typeof e && "function" != typeof e) return f; if (o = t ? n : r) { if (o.has(e)) return o.get(e); o.set(e, f); } for (const t in e) "default" !== t && {}.hasOwnProperty.call(e, t) && ((i = (o = Object.defineProperty) && Object.getOwnPropertyDescriptor(e, t)) && (i.get || i.set) ? o(f, t, i) : f[t] = e[t]); return f; })(e, t); }
const initialContext = _emm.default.getManagedConfig();
const Context = /*#__PURE__*/(0, _react.createContext)(initialContext);
function useManagedConfig() {
  return (0, _react.useContext)(Context);
}
const Provider = ({
  children
}) => {
  const [managed, setManaged] = (0, _react.useState)(_emm.default.getManagedConfig());
  (0, _react.useEffect)(() => {
    const listener = _emm.default.addListener(config => {
      setManaged(config);
    });
    return () => {
      listener.remove();
    };
  });
  return /*#__PURE__*/(0, _jsxRuntime.jsx)(Context.Provider, {
    value: managed,
    children: children
  });
};
exports.Provider = Provider;
function withManagedConfig(Component) {
  return function ManagedConfigComponent(props) {
    return /*#__PURE__*/(0, _jsxRuntime.jsx)(Context.Consumer, {
      children: managedConfig => /*#__PURE__*/(0, _jsxRuntime.jsx)(Component, {
        ...props,
        managedConfig: managedConfig
      })
    });
  };
}
var _default = exports.default = Context;
//# sourceMappingURL=context.js.map