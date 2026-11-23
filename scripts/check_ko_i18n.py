#!/usr/bin/env python3
"""한국어 번역(ko.json)을 영어 원문과 맞춰 본다.

오류 (exit 1)
  - 번역이 없거나 빈 키
  - 자리표시자({name}, {count, plural, ...}, {{.Name}}) 이름이 원문과 다름
  - 서버 문구의 %v, %s 개수·순서가 원문과 다름
  - 태그(<b>, <link> 등) 종류가 원문과 다름
  - ICU 문법 오류, plural/select에 other가 없음, select 분기가 원문과 다름
경고
  - 기준 문서(docs/korean-translation-guide.md)에서 피하기로 한 표현

사용법: python3 scripts/check_ko_i18n.py [web|server|desktop|mobile ...]
"""
import json
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
APPS = {
    'web': 'platform/webapp/channels/src/i18n',
    'server': 'platform/server/i18n',
    'desktop': 'desktop/i18n',
    'mobile': 'mobile/assets/base/i18n',
}
BANNED = ['매터모스트', 'Mattermost', '글타래', '전자우편', '데스크탑', '당신', '하십시오', '성공적으로']
# Mattermost가 들어가도 되는 문맥 (라이선스·URL·코드 식별자)
BANNED_OK = re.compile(r'Mattermost (MIT Compiled|Source Available) License|mattermost\.com|[\w./@-]Mattermost|Mattermost[\w/-]')
TAG = re.compile(r'</?([A-Za-z][\w-]*)\s*/?>')
GO_TEMPLATE = re.compile(r'\{\{[^}]*\}\}')
PRINTF = re.compile(r'%(?:\[\d+\])?[-+# 0]*\d*(?:\.\d+)?[vsdqfgtxXeE]')


def load_pairs(app):
    """{키: (영어, 한국어)}. 서버 복수형은 'id#other'처럼 갈래별 키로 편다."""
    base = ROOT / APPS[app]
    en = json.loads((base / 'en.json').read_text(encoding='utf-8'))
    ko = json.loads((base / 'ko.json').read_text(encoding='utf-8'))
    if app == 'server':
        kod = {x['id']: x.get('translation') for x in ko}
        pairs = {}
        for x in en:
            e, k = x['translation'], kod.get(x['id'])
            if isinstance(e, dict):
                pairs[x['id'] + '#other'] = (e.get('other', ''), (k or {}).get('other') if isinstance(k, dict) else k)
            else:
                pairs[x['id']] = (e, k)
        return pairs
    if app == 'web':
        return {key: (v['defaultMessage'], ko.get(key)) for key, v in en.items()}
    return {key: (v, ko.get(key)) for key, v in en.items()}


class ICUError(ValueError):
    pass


def icu_args(msg):
    """ICU 메시지의 인자를 [(이름, 종류, 분기 키 집합)]으로 돌려준다."""
    args, n = [], len(msg)

    def text(i):
        while i < n:
            c = msg[i]
            if c == "'":
                if i + 1 < n and msg[i + 1] == "'":
                    i += 2
                    continue
                if i + 1 < n and msg[i + 1] in '{}#|':
                    j = msg.find("'", i + 1)
                    i = n if j < 0 else j + 1
                    continue
            elif c == '{':
                i = arg(i + 1)
                continue
            elif c == '}':
                return i + 1
            i += 1
        return i

    def arg(i):
        j = i
        while j < n and msg[j] not in ',}':
            j += 1
        if j >= n:
            raise ICUError('닫히지 않은 {')
        name = msg[i:j].strip()
        if msg[j] == '}':
            args.append((name, '', frozenset()))
            return j + 1
        k = j + 1
        while k < n and msg[k] not in ',}':
            k += 1
        typ = msg[j + 1:k].strip()
        if typ in ('plural', 'select', 'selectordinal') and k < n and msg[k] == ',':
            i2, keys = k + 1, set()
            while True:
                m = re.compile(r'\s*(offset:\s*\d+|=?[\w-]+)\s*').match(msg, i2)
                if not m:
                    if re.compile(r'\s*\}').match(msg, i2):
                        if 'other' not in keys:
                            raise ICUError(f'{name}: other 분기가 없음')
                        args.append((name, typ, frozenset(keys)))
                        return msg.index('}', i2) + 1
                    raise ICUError(f'{name}: 분기를 읽지 못함')
                i2 = m.end()
                if m.group(1).startswith('offset'):
                    continue
                if i2 >= n or msg[i2] != '{':
                    raise ICUError(f'{name}: 분기 {m.group(1)} 뒤에 {{가 없음')
                keys.add(m.group(1))
                i2 = text(i2 + 1)
        depth, i2 = 1, k
        while i2 < n and depth:
            depth += {'{': 1, '}': -1}.get(msg[i2], 0)
            i2 += 1
        args.append((name, typ, frozenset()))
        return i2

    end = text(0)
    if end < n:
        raise ICUError('짝이 맞지 않는 }')
    return args


def problems(app, en, ko):
    """(오류 목록, 경고 목록)"""
    errors, warnings = [], []
    if not isinstance(ko, str) or not ko.strip():
        return ['번역 없음'], []
    if app == 'server':
        if set(GO_TEMPLATE.findall(en)) != set(GO_TEMPLATE.findall(ko)):
            errors.append(f'템플릿 다름: {sorted(set(GO_TEMPLATE.findall(en)))} / {sorted(set(GO_TEMPLATE.findall(ko)))}')
        # %v, %s는 순서대로 채워지므로 개수와 순서가 같아야 한다
        if PRINTF.findall(en) != PRINTF.findall(ko):
            errors.append(f'형식 지정자 다름: {PRINTF.findall(en)} / {PRINTF.findall(ko)}')
    else:
        try:
            ea = icu_args(en)
        except ICUError:
            ea = None  # 원문부터 ICU가 아니면 비교하지 않는다
        if ea is not None:
            try:
                ka = icu_args(ko)
            except ICUError as err:
                errors.append(f'ICU 오류: {err}')
            else:
                # 이름만 비교한다. 한국어는 복수형 없이 {count}만 써도 된다
                if {a for a, _, _ in ea} != {a for a, _, _ in ka}:
                    errors.append(f'자리표시자 다름: {sorted({a for a, _, _ in ea})} / {sorted({a for a, _, _ in ka})}')
                for name, typ, keys in ka:
                    if typ == 'select':
                        want = {k for a, t, k in ea if a == name and t == 'select'}
                        if want and keys not in want:
                            errors.append(f'{name}: select 분기 다름')
    if set(TAG.findall(en)) != set(TAG.findall(ko)):
        errors.append(f'태그 다름: {sorted(set(TAG.findall(en)))} / {sorted(set(TAG.findall(ko)))}')
    for word in BANNED:
        if word in ko and not (word == 'Mattermost' and BANNED_OK.search(ko)):
            warnings.append(f'피할 표현: {word}')
    return errors, warnings


def main():
    apps = sys.argv[1:] or list(APPS)
    failed = False
    for app in apps:
        pairs = load_pairs(app)
        n_err = n_warn = 0
        for key, (en, ko) in pairs.items():
            errors, warnings = problems(app, en, ko)
            for msg in errors:
                print(f'[{app}] 오류 {key}: {msg}')
            for msg in warnings:
                print(f'[{app}] 경고 {key}: {msg}')
            n_err += len(errors)
            n_warn += len(warnings)
        print(f'{app}: 키 {len(pairs)}개, 오류 {n_err}, 경고 {n_warn}')
        failed |= n_err > 0
    sys.exit(1 if failed else 0)


def self_test():
    assert icu_args('{count, plural, one {# file} other {# files}} in {channel}') == [
        ('count', 'plural', frozenset({'one', 'other'})), ('channel', '', frozenset())]
    assert problems('web', '{n, plural, =0 {None} one {# item} other {# items}}', '{n, plural, =0 {없음} other {#개}}') == ([], [])
    assert problems('web', 'Hi {name}', '안녕하세요')[0]
    assert problems('web', '{t, select, a {A} b {B} other {C}}', '{t, select, a {가} other {다}}')[0]
    assert problems('web', '<b>{n}</b> left', '{n}개 남음')[0]
    assert problems('web', '{count} {count, plural, one {channel} other {channels}}', '채널 {count}개') == ([], [])
    assert problems('server', 'Hi {{.Name}}', '{{.Name}} 님 안녕하세요') == ([], [])
    assert problems('server', '%v added %v', '%v 님이 %v 님을 추가했습니다') == ([], [])
    assert problems('server', 'from %s to %d', '%d에서 %s로')[0]
    assert problems('web', 'About Mattermost', '매터모스트 정보')[1]
    assert problems('web', "It''s {x}", '{x}입니다') == ([], [])


if __name__ == '__main__':
    self_test()
    main()
