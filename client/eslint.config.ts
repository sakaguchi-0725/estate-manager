import { globalIgnores } from 'eslint/config'
import { defineConfigWithVueTs, vueTsConfigs } from '@vue/eslint-config-typescript'
import pluginVue from 'eslint-plugin-vue'
import pluginVitest from '@vitest/eslint-plugin'
import pluginBoundaries from 'eslint-plugin-boundaries'
import pluginCheckFile from 'eslint-plugin-check-file'
import skipFormatting from 'eslint-config-prettier/flat'

// To allow more languages other than `ts` in `.vue` files, uncomment the following lines:
// import { configureVueProject } from '@vue/eslint-config-typescript'
// configureVueProject({ scriptLangs: ['ts', 'tsx'] })
// More info at https://github.com/vuejs/eslint-config-typescript/#advanced-setup

export default defineConfigWithVueTs(
  {
    name: 'app/files-to-lint',
    files: ['**/*.{vue,ts,mts,tsx}'],
  },

  globalIgnores(['**/dist/**', '**/dist-ssr/**', '**/coverage/**', '**/storybook-static/**']),

  ...pluginVue.configs['flat/essential'],
  vueTsConfigs.recommended,

  {
    rules: {
      'vue/multi-word-component-names': 'off',
    },
  },

  {
    name: 'app/filename',
    files: ['src/**/*.{vue,ts}'],
    plugins: { 'check-file': pluginCheckFile },
    rules: {
      'check-file/filename-naming-convention': [
        'error',
        { 'src/**/*.{vue,ts}': 'KEBAB_CASE' },
        { ignoreMiddleExtensions: true },
      ],
    },
  },

  {
    ...pluginVitest.configs.recommended,
    files: ['src/**/__tests__/*'],
  },

  {
    name: 'app/fsd',
    files: ['src/**/*.{vue,ts}'],
    plugins: { boundaries: pluginBoundaries },
    settings: {
      'import/resolver': {
        typescript: {
          project: './tsconfig.app.json',
          extensions: ['.ts', '.vue'],
        },
      },
      'boundaries/elements': [
        { type: 'app', pattern: 'src/app' },
        { type: 'pages', pattern: 'src/pages/*', capture: ['slice'] },
        { type: 'features', pattern: 'src/features/*', capture: ['slice'] },
        {
          type: 'shared-part',
          pattern: 'src/shared/{ui,lib}/*',
          capture: ['part'],
        },
        { type: 'shared', pattern: 'src/shared' },
      ],
    },
    rules: {
      'boundaries/no-unknown-files': 'error',
      'boundaries/dependencies': [
        'error',
        {
          default: 'disallow',
          policies: [
            {
              from: { element: { type: 'app' } },
              allow: {
                to: { element: { types: ['pages', 'features', 'shared', 'shared-part'] } },
              },
            },
            {
              from: { element: { type: 'pages' } },
              allow: { to: { element: { types: ['features', 'shared', 'shared-part'] } } },
            },
            {
              from: { element: { type: 'features' } },
              allow: { to: { element: { types: ['shared', 'shared-part'] } } },
            },
            {
              from: { element: { types: ['shared', 'shared-part'] } },
              allow: { to: { element: { types: ['shared', 'shared-part'] } } },
            },
            {
              disallow: {
                to: {
                  element: {
                    types: ['pages', 'features', 'shared-part'],
                    fileInternalPath: '!index.ts',
                  },
                },
              },
              message:
                'スライスと shared/ui・shared/lib の部品は外から index.ts 経由で import する',
            },
          ],
        },
      ],
    },
  },

  skipFormatting,
)
