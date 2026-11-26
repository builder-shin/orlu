// Copyright (c) 2016-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.
// 자동 업데이트 빌더용: 게시된 버전 확인(published), 버전 비교(is-newer), 오래된 버전 삭제(prune).
// published는 npm ci 전에도 돌아야 해서 외부 패키지를 쓰지 않고, S3 SDK는 prune에서만 불러온다.
import {pathToFileURL} from 'node:url';

export function parseLatestVersion(text) {
    return text.match(/^version:\s*['"]?([^'"\s]+)/m)?.[1] ?? null;
}

const parts = (v) => v.split('.').map(Number);
const newestFirst = (a, b) => {
    const [x, y] = [parts(a), parts(b)];
    return (y[0] - x[0]) || (y[1] - x[1]) || (y[2] - x[2]);
};

// version이 others(빈 값은 뺀다)의 모든 버전보다 새것이면 참
export function isNewer(version, ...others) {
    return others.filter(Boolean).every((other) => newestFirst(version, other) < 0);
}

export function selectKeysToDelete(keys, keep) {
    const versionOf = (key) => key.match(/\d+\.\d+\.\d+/)?.[0];
    const versions = [...new Set(keys.map(versionOf).filter(Boolean))].sort(newestFirst);
    const kept = new Set(versions.slice(0, keep));
    return keys.filter((key) => versionOf(key) && !kept.has(versionOf(key)));
}

const latestFile = (os) => (os === 'mac' ? 'latest-mac.yml' : 'latest.yml');

// 404만 '아직 없음'(빈 값)이다. 그 밖의 실패를 없음으로 보면 빌더가 같은 버전을 끝없이 다시 올린다
export async function fetchPublished(os) {
    const base = process.env.ORLU_UPDATES_URL || 'https://updates.beginbuddy.com';

    // 캐시 규칙이 걸려 있어도 지금 내용을 받게 주소를 매번 바꾼다
    const url = `${base}/${os}/${latestFile(os)}?t=${Date.now()}`;
    const res = await fetch(url, {cache: 'no-store', signal: AbortSignal.timeout(30000)});
    if (res.status === 404) {
        return '';
    }
    if (!res.ok) {
        throw new Error(`${url}: HTTP ${res.status}`);
    }
    const version = parseLatestVersion(await res.text());
    if (!version) {
        throw new Error(`${url}: version이 없습니다`);
    }
    return version;
}

async function prune(os, keep) {
    const {DeleteObjectsCommand, ListObjectsV2Command, S3Client} = await import('@aws-sdk/client-s3');
    const s3 = new S3Client({region: 'auto', endpoint: process.env.ORLU_R2_ENDPOINT});
    const Bucket = process.env.ORLU_R2_BUCKET;
    const keys = [];
    let ContinuationToken;
    do {
        // eslint-disable-next-line no-await-in-loop -- 다음 페이지 토큰이 앞 응답에 있다
        const page = await s3.send(new ListObjectsV2Command({Bucket, Prefix: `${os}/`, ContinuationToken}));
        keys.push(...(page.Contents ?? []).map((o) => o.Key));
        ContinuationToken = page.IsTruncated ? page.NextContinuationToken : undefined;
    } while (ContinuationToken);
    const doomed = selectKeysToDelete(keys, keep);
    if (doomed.length) {
        await s3.send(new DeleteObjectsCommand({Bucket, Delete: {Objects: doomed.map((Key) => ({Key}))}}));
    }
    return doomed;
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
    const [cmd, ...args] = process.argv.slice(2);
    const os = args[0];
    const keep = args[1] ?? '3';
    if (cmd === 'is-newer' && args.length > 0) {
        process.exitCode = isNewer(...args) ? 0 : 1;
    } else if (cmd === 'published' && ['win', 'mac'].includes(os)) {
        try {
            console.log(await fetchPublished(os));
        } catch (error) {
            console.error(`게시된 버전을 확인하지 못했습니다: ${error.message}`);
            process.exitCode = 1;
        }

    // keep이 숫자가 아니면 slice(0, NaN)이 되어 모든 버전을 지우므로 1 이상 정수만 받는다
    } else if (cmd === 'prune' && ['win', 'mac'].includes(os) && (/^[1-9]\d*$/).test(keep)) {
        for (const key of await prune(os, Number(keep))) {
            console.log(key);
        }
    } else {
        console.error('usage: r2.mjs published <win|mac> | is-newer <version> [other...] | prune <win|mac> [keep=3]');
        process.exitCode = 2;
    }
}
