"use strict";
var __rest = (this && this.__rest) || function (s, e) {
    var t = {};
    for (var p in s) if (Object.prototype.hasOwnProperty.call(s, p) && e.indexOf(p) < 0)
        t[p] = s[p];
    if (s != null && typeof Object.getOwnPropertySymbols === "function")
        for (var i = 0, p = Object.getOwnPropertySymbols(s); i < p.length; i++) {
            if (e.indexOf(p[i]) < 0 && Object.prototype.propertyIsEnumerable.call(s, p[i]))
                t[p[i]] = s[p[i]];
        }
    return t;
};
var __importDefault = (this && this.__importDefault) || function (mod) {
    return (mod && mod.__esModule) ? mod : { "default": mod };
};
Object.defineProperty(exports, "__esModule", { value: true });
const react_1 = __importDefault(require("react"));
const AiSummarizeIcon = (_a) => {
    var { size, color } = _a, rest = __rest(_a, ["size", "color"]);
    return (react_1.default.createElement("svg", Object.assign({ xmlns: "http://www.w3.org/2000/svg", version: "1.1", width: size || '1em', height: size || '1em', fill: color || 'currentColor', viewBox: "0 0 24 24" }, rest),
        react_1.default.createElement("path", { d: "M12 6L11.12 9.12L8 10L11.12 10.88L12 14L12.88 10.88L16 10L12.88 9.12L12 6Z", fill: "black" }),
        react_1.default.createElement("path", { d: "M15.9999 10.8L15.6479 12.048L14.3999 12.4L15.6479 12.752L15.9999 14L16.3519 12.752L17.5999 12.4L16.3519 12.048L15.9999 10.8Z", fill: "black" }),
        react_1.default.createElement("path", { d: "M7.9999 6L7.6479 7.248L6.3999 7.6L7.6479 7.952L7.9999 9.2L8.3519 7.952L9.5999 7.6L8.3519 7.248L7.9999 6Z", fill: "black" }),
        react_1.default.createElement("path", { d: "M20 2H4C2.9 2 2 2.9 2 4V22L6 18H20C21.1 18 22 17.1 22 16V4C22 2.9 21.1 2 20 2ZM20 16H5.2L4 17.2V4H20V16Z", fill: "black" })));
};
exports.default = AiSummarizeIcon;
