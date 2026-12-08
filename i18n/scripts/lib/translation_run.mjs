// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

// Whether this checkout is a translation run, the only kind of branch that may
// change a non-English catalog. Anything else leaves them to the next run, even
// to remove keys en.json dropped, so that it never conflicts with one.
//
// I18N_TRANSLATION_RUN says so when it is set, to true or false.
// server/Makefile reads the same variable, the same way.
//
// okrbest: this fork changes ko (and, in upstream syncs, the other catalogs) on
// feature and sync branches too (constitution principle V), so an unset variable
// counts as a translation run and nothing is blocked. "branch" asks for
// upstream's rule, that only a branch named translations/* is a run; the tests
// use it. See spec-docs/upstream/upstream-adapted-divergences.md.
import {currentBranch} from './repo.mjs';

export const TRANSLATION_BRANCH_PREFIX = 'translations/';
const TRANSLATION_RUN_ENV = 'I18N_TRANSLATION_RUN';

// eslint-disable-next-line no-process-env
export function isTranslationRun(root, env = process.env) {
    const flag = env[TRANSLATION_RUN_ENV];
    if (flag === 'true') {
        return true;
    }
    if (flag === 'false') {
        return false;
    }
    if (flag === 'branch') {
        return (currentBranch(root) ?? '').startsWith(TRANSLATION_BRANCH_PREFIX);
    }
    if (flag) {
        throw new Error(`${TRANSLATION_RUN_ENV} is ${JSON.stringify(flag)}; set it to true or false, to branch to go by the branch name, or leave it unset`);
    }
    return true;
}
