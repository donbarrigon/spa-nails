import { readdirSync } from 'node:fs';
import tailwindcss from '@tailwindcss/vite';
import laravel from 'laravel-vite-plugin';
import { defineConfig, lazyPlugins } from 'vite-plus';

// Cada página de ../web/web/<página>.dart se compila a resources/js/dart/<página>.js
// (ver ../web/tool/build_js.dart) y es una entrada de Vite.
const dartPages = readdirSync('../web/web')
    .filter((file) => file.endsWith('.dart'))
    .map((file) => `resources/js/dart/${file.replace(/\.dart$/, '.js')}`);

export default defineConfig({
    lint: {
        ignorePatterns: ['public/**', 'storage/**', 'resources/js/dart/**'],
        options: { denyWarnings: true, typeAware: true, typeCheck: true },
    },
    fmt: {
        printWidth: 120,
        tabWidth: 4,
        singleQuote: true,
        ignorePatterns: ['**/*.md', 'resources/views/**', 'resources/js/dart/**'],
    },
    plugins: lazyPlugins(() => [
        laravel({
            input: [
                'resources/css/app.css',
                'resources/css/auth.css',
                'resources/css/home.css',
                'resources/css/profile.css',
                'resources/css/catalog.css',
                'resources/css/appointments.css',
                'resources/css/messages.css',
                ...dartPages,
            ],
            assets: ['resources/images/**', 'resources/fonts/**'],
            refresh: false,
            detectTls: false,
        }),
        tailwindcss(),
    ]),
    server: {
        host: 'localhost',
        watch: { ignored: ['**/storage/**'] },
        // Los source maps del JS de Dart apuntan al código de ../web y ../packages.
        fs: { allow: ['..'] },
    },
});
