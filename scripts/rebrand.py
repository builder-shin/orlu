#!/usr/bin/env python3
"""화면에 보이는 제품 이름 'Mattermost'를 'orlu'로 바꾼다.

업스트림을 반영한 뒤 다시 실행하면 새로 들어온 문구만 바뀐다 (이미 바뀐 곳은 그대로).

바꾸는 곳
  - 번역 JSON의 문구 값 (웹앱, 서버, 데스크톱, 모바일의 모든 언어)
  - 소스의 기본 문구: defaultMessage, localizeMessage('id', '기본 문구')
  화면에 보이는 저작권 표기(Mattermost, Inc.)와 에디션·플러그인 이름도 orlu로 바꾼다.
안 바꾸는 곳
  - 코드 식별자, 패키지, URL, 헤더 이름 (MattermostServer, X-Mattermost-..., mattermost.com)
  - 소스 파일의 저작권 헤더와 LICENSE/NOTICE 파일 (라이선스 조건이라 유지)
  - 테스트 파일 (테스트가 쓰는 문구는 테스트 쪽에서 맞춘다)
그 밖의 화면 문구(로고, 앱 이름, 하드코딩된 문자열)는 손으로 고쳤다. README 참고.

사용법: python3 scripts/rebrand.py
"""
import json
import re
import subprocess
import sys
from pathlib import Path

NEW = 'orlu'
ROOT = Path(__file__).resolve().parent.parent

# 화면 저작권 줄: 'Copyright 2015 - {currentYear} Mattermost, Inc.' → 'Copyright {currentYear} orlu.'
COPYRIGHT_START_YEAR = re.compile(r'((?:Copyright|©)\s*)2015\s*-\s*((?:\{\w+\}|\d{4})\s*Mattermost,?\s+Inc\b)')
COMPANY = re.compile(r'Mattermost,?\s+Inc\b')
IDENT_BEFORE = re.compile(r'[A-Za-z0-9_./@\-]\Z')
IDENT_AFTER = re.compile(r'[A-Za-z0-9_\-/@]|\.\w')
ESCAPE_BEFORE = re.compile(r'(?<!\\)\\[ntr]\Z')  # JSON/JS 문자열 안의 \n 다음은 단어 경계로 본다
KOREAN_NAME = '매터모스트'  # 한국어 번역에 쓰인 음역. 받침이 없어 조사(를/가/와)는 그대로 맞는다


def has_name(s):
    return 'Mattermost' in s or KOREAN_NAME in s


def brand(s):
    s = COMPANY.sub(NEW, COPYRIGHT_START_YEAR.sub(r'\1\2', s)).replace(KOREAN_NAME, NEW)
    out, last = [], 0
    for m in re.finditer('Mattermost', s):
        before, after = s[:m.start()], s[m.end():]
        if IDENT_BEFORE.search(before) and not ESCAPE_BEFORE.search(before):
            continue
        if IDENT_AFTER.match(after):
            continue
        out += [s[last:m.start()], NEW]
        last = m.end()
    out.append(s[last:])
    return ''.join(out)


# ---- 번역 JSON: 한 줄에 "키": "값" 하나씩인 형식만 다룬다. 결과는 파싱해서 검증한다.
SKIP_KEYS = {'id', 'description'}  # 서버 i18n의 id, 웹앱 en.json의 번역자용 설명
PAIR = re.compile(r'^(\s*"((?:[^"\\]|\\.)*)"\s*:\s*")((?:[^"\\]|\\.)*)("\s*,?\s*)$')


def transform_obj(o, key=None):
    if isinstance(o, str):
        return o if key in SKIP_KEYS else brand(o)
    if isinstance(o, list):
        return [transform_obj(x) for x in o]
    if isinstance(o, dict):
        return {k: transform_obj(v, k) for k, v in o.items()}
    return o


def rebrand_json(path):
    text = path.read_text(encoding='utf-8')
    lines = text.split('\n')
    for i, line in enumerate(lines):
        m = PAIR.match(line)
        if m and m.group(2) not in SKIP_KEYS and has_name(m.group(3)):
            lines[i] = m.group(1) + brand(m.group(3)) + m.group(4)
    new = '\n'.join(lines)
    if json.loads(new) != transform_obj(json.loads(text)):
        sys.exit(f'{path}: 줄 단위 치환 결과가 검증과 다르다 (형식이 다른 줄이 있음)')
    return new


# ---- 소스의 기본 문구
LITERAL = r'''(['"`])((?:\\.|(?!\{q})[^\\])*)\{q}'''
MESSAGE_DEFAULTS = [
    re.compile(r'(\bdefaultMessage\s*[:=]\s*\{?\s*)' + LITERAL.format(q=2), re.S),
    re.compile(r'''(\blocalizeMessage\(\s*['"][^'"]*['"]\s*,\s*)''' + LITERAL.format(q=2), re.S),
]
TEST_FILE = re.compile(r'(\.test\.|\.spec\.|__tests__|__snapshots__|__mocks__|/tests?/|e2e|\.stories\.)')


def rebrand_source(path):
    text = path.read_text(encoding='utf-8')
    for pattern in MESSAGE_DEFAULTS:
        text = pattern.sub(lambda m: m.group(1) + m.group(2) + brand(m.group(3)) + m.group(2), text)
    return text


TARGETS = [
    # (파일 목록을 뽑을 경로, 처리 함수, 파일 고르기)
    ('platform/webapp/channels/src/i18n', rebrand_json, lambda p: p.endswith('.json')),
    ('platform/server/i18n', rebrand_json, lambda p: p.endswith('.json')),
    ('desktop/i18n', rebrand_json, lambda p: p.endswith('.json')),
    ('mobile/assets/base/i18n', rebrand_json, lambda p: p.endswith('.json')),
    ('platform/webapp', rebrand_source, lambda p: re.search(r'\.[jt]sx?$', p) and not TEST_FILE.search(p)),
    ('desktop/src', rebrand_source, lambda p: re.search(r'\.[jt]sx?$', p) and not TEST_FILE.search(p)),
    ('mobile/app', rebrand_source, lambda p: re.search(r'\.[jt]sx?$', p) and not TEST_FILE.search(p)),
    ('mobile/share_extension', rebrand_source, lambda p: re.search(r'\.[jt]sx?$', p) and not TEST_FILE.search(p)),
]


def self_test():
    cases = {
        'Welcome to Mattermost!': 'Welcome to orlu!',
        'Mattermost에서 알림': 'orlu에서 알림',
        'Entra ID.\nMattermost uses': 'Entra ID.\norlu uses',
        'About Mattermost': 'About orlu',
        'Mattermost.': 'orlu.',
        'Download the Mattermost Desktop App': 'Download the orlu Desktop App',
        r'line\nMattermost': r'line\norlu',
        '"Mattermost"': '"orlu"',
        'X-Mattermost-Session': 'X-Mattermost-Session',
        'MattermostLogo': 'MattermostLogo',
        '@mattermost/types Mattermost/5.0': '@mattermost/types Mattermost/5.0',
        'Copyright 2015 - {currentYear} Mattermost, Inc. All rights reserved': 'Copyright {currentYear} orlu. All rights reserved',
        '© 2024 Mattermost Inc.': '© 2024 orlu.',
        'send data to Mattermost, Inc. Read': 'send data to orlu. Read',
        'Upgrade to Mattermost Enterprise': 'Upgrade to orlu Enterprise',
        'Contact Mattermost to renew': 'Contact orlu to renew',
        'https://mattermost.com': 'https://mattermost.com',
        '매터모스트를 시작합니다': 'orlu를 시작합니다',
    }
    for given, want in cases.items():
        got = brand(given)
        assert got == want, f'brand({given!r}) = {got!r}, want {want!r}'
    src = "defaultMessage='About Mattermost'\nlocalizeMessage('a.b', \"Quit Mattermost\")\nconst x = 'Mattermost';"
    want = "defaultMessage='About orlu'\nlocalizeMessage('a.b', \"Quit orlu\")\nconst x = 'Mattermost';"
    out = src
    for pattern in MESSAGE_DEFAULTS:
        out = pattern.sub(lambda m: m.group(1) + m.group(2) + brand(m.group(3)) + m.group(2), out)
    assert out == want, out


def main():
    self_test()
    for base, handler, wanted in TARGETS:
        files = subprocess.check_output(['git', 'ls-files', base], cwd=ROOT, text=True).split()
        changed = 0
        for rel in files:
            if not wanted(rel):
                continue
            path = ROOT / rel
            old = path.read_text(encoding='utf-8')
            if not has_name(old):
                continue
            new = handler(path)
            if new != old:
                path.write_text(new, encoding='utf-8')
                changed += 1
        print(f'{base}: {changed}개 파일 변경')


if __name__ == '__main__':
    main()
