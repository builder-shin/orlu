// Copyright (c) 2016-present Orlu, Inc. All Rights Reserved.
// See LICENSE.txt for license information.
// 자동 업데이트 빌더용: 게시된 버전 확인(published)과 오래된 버전 삭제(prune).
// published는 npm ci 전에도 돌아야 해서 외부 패키지를 쓰지 않고, S3 SDK는 prune에서만 불러온다.
import {pathToFileURL} from 'node:url';

export function parseLatestVersion(text) {
    return text.match(/^version:\s*['"]?([^'"\s]+)/m)?.[1] ?? null;
}

export function selectKeysToDelete(keys, keep) {
    const versionOf = (key) => key.match(/\d+\.\d+\.\d+/)?.[0];
    const parts = (v) => v.split('.').map(Number);
    const newestFirst = (a, b) => {
        const [x, y] = [parts(a), parts(b)];
        return (y[0] - x[0]) || (y[1] - x[1]) || (y[2] - x[2]);
    };
    const versions = [...new Set(keys.map(versionOf).filter(Boolean))].sort(newestFirst);
    const kept = new Set(versions.slice(0, keep));
    return keys.filter((key) => versionOf(key) && !kept.has(versionOf(key)));
}

const latestFile = (os) => (os === 'mac' ? 'latest-mac.yml' : 'latest.yml');

async function published(os) {
    const base = process.env.ORLU_UPDATES_URL || 'https://updates.beginbuddy.com';
    try {
        const res = await fetch(`${base}/${os}/${latestFile(os)}`, {cache: 'no-store'});
        return res.ok ? parseLatestVersion(await res.text()) ?? '' : '';
    } catch {
        return '';
    }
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
    const [cmd, os, keep = '3'] = process.argv.slice(2);

    // keep이 숫자가 아니면 slice(0, NaN)이 되어 모든 버전을 지우므로 1 이상 정수만 받는다
    if (!['published', 'prune'].includes(cmd) || !['win', 'mac'].includes(os) || !(/^[1-9]\d*$/).test(keep)) {
        console.error('usage: r2.mjs published <win|mac> | prune <win|mac> [keep=3]');
        process.exitCode = 2;
    } else if (cmd === 'published') {
        console.log(await published(os));
    } else {
        for (const key of await prune(os, Number(keep))) {
            console.log(key);
        }
    }
}
