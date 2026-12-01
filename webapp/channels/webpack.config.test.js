// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

/* eslint-disable no-process-env */

const {execFileSync} = require('child_process');
const fs = require('fs');
const os = require('os');
const path = require('path');

// Builds a one-line entry into the given output directory using the web app's own output.clean setting. This runs in
// a separate Node process because webpack.config.js decides between dev and production from npm_lifecycle_event when
// it is first loaded, and because webpack needs Node globals that the jsdom test environment doesn't provide.
const BUILD_SCRIPT = `
    const webpack = require('webpack');

    const [configPath, context, outputPath] = process.argv.slice(1);

    (async () => {
        const exported = require(configPath);
        const config = typeof exported === 'function' ? await exported() : exported;

        webpack({
            mode: 'development',
            context,
            entry: './entry.js',
            output: {path: outputPath, clean: config.output.clean},
        }, (err, stats) => {
            if (err || stats.hasErrors()) {
                console.error(err || stats.toString('errors-only'));
                process.exit(1);
            }
        });
    })();
`;

// The server copies each plugin's webapp bundle into <output>/plugins (PluginSettings.ClientDirectory) when the
// plugin is activated, which usually happens before the watcher's first build finishes.
describe('webpack.config.js output.clean', () => {
    let workDir;
    let outputDir;
    let pluginBundle;
    let staleAsset;

    function buildAs(npmTarget) {
        execFileSync(process.execPath, [
            '-e',
            BUILD_SCRIPT,
            path.join(__dirname, 'webpack.config.js'),
            workDir,
            outputDir,
        ], {
            cwd: __dirname,
            env: {...process.env, npm_lifecycle_event: npmTarget},
            stdio: 'pipe',
        });
    }

    beforeEach(() => {
        workDir = fs.mkdtempSync(path.join(os.tmpdir(), 'webapp-clean-'));
        outputDir = path.join(workDir, 'dist');
        pluginBundle = path.join(outputDir, 'plugins', 'focalboard', 'focalboard_bundle.js');
        staleAsset = path.join(outputDir, 'main.stale.js');

        fs.writeFileSync(path.join(workDir, 'entry.js'), 'module.exports = 1;\n');
        fs.mkdirSync(path.dirname(pluginBundle), {recursive: true});
        fs.writeFileSync(pluginBundle, '// plugin bundle copied by the server\n');
        fs.writeFileSync(staleAsset, '// left over from a previous build\n');
    });

    afterEach(() => {
        fs.rmSync(workDir, {recursive: true, force: true});
    });

    test('npm run run keeps plugin bundles the server copied into the output directory', () => {
        buildAs('run');

        expect(fs.existsSync(path.join(outputDir, 'main.js'))).toBe(true);
        expect(fs.existsSync(pluginBundle)).toBe(true);
        expect(fs.existsSync(staleAsset)).toBe(false);
    });

    test('npm run build still empties the whole output directory', () => {
        buildAs('build');

        expect(fs.existsSync(path.join(outputDir, 'main.js'))).toBe(true);
        expect(fs.existsSync(pluginBundle)).toBe(false);
        expect(fs.existsSync(staleAsset)).toBe(false);
    });
});
