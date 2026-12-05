import { execFileSync } from 'node:child_process'
import { createRequire } from 'node:module'
import { dirname } from 'node:path'
import { defineConfig } from 'vitepress'

const require = createRequire(import.meta.url)

// ```plantuml をビルド時に SVG へ変換する（plantuml は mise で導入）
function renderPlantUml(source: string): string {
  const text = source.trimStart().startsWith('@start') ? source : `@startuml\n${source}\n@enduml\n`
  return execFileSync('plantuml', ['-tsvg', '-pipe', '-charset', 'UTF-8'], { input: text, encoding: 'utf8' })
}

export default defineConfig({
  title: 'estate-manager',
  lang: 'ja',
  // GitHub Pages のプロジェクトサイトは /<repo>/ 配下で配信されるため、CI から渡す
  base: process.env.DOCS_BASE ?? '/',
  // md はリポジトリの docs/ に置き、このディレクトリはサイト生成専用にする
  srcDir: '../../docs',
  // API 仕様書の HTML は VitePress ではなく CI の redocly で生成する
  ignoreDeadLinks: [/^\.?\/?05_api\//],
  vite: {
    // docs/ は node_modules の外にあるため、md から import される vue をこのディレクトリの依存に向ける
    resolve: { alias: { vue: dirname(require.resolve('vue/package.json')) } },
    // mermaid は図があるページでのみ遅延読み込みされるため、チャンクサイズ警告は抑制
    build: { chunkSizeWarningLimit: 4000 },
  },
  markdown: {
    config(md) {
      // VitePress 以外のページはクライアント側のルーターで開けないため、通常の遷移にする
      const linkOpen = md.renderer.rules.link_open
      md.renderer.rules.link_open = (tokens, idx, options, env, self) => {
        if (tokens[idx].attrGet('href')?.includes('05_api/')) tokens[idx].attrSet('target', '_self')
        return linkOpen ? linkOpen(tokens, idx, options, env, self) : self.renderToken(tokens, idx, options)
      }
      const fallback = md.renderer.rules.fence!
      md.renderer.rules.fence = (tokens, idx, options, env, self) => {
        const token = tokens[idx]
        const lang = token.info.trim()
        if (lang === 'plantuml') {
          // Vue テンプレートとして解釈させないため img の data URI で埋め込む
          const svg = Buffer.from(renderPlantUml(token.content)).toString('base64')
          return `<p class="plantuml"><img src="data:image/svg+xml;base64,${svg}" alt="PlantUML diagram" /></p>`
        }
        if (lang === 'mermaid') {
          // mermaid はクライアント側で描画する（ダークモード追従のため）
          return `<Mermaid code="${encodeURIComponent(token.content)}" />`
        }
        return fallback(tokens, idx, options, env, self)
      }
    },
  },
})
