import 'vue-router'

declare module 'vue-router' {
  interface RouteMeta {
    layout?: 'user' | 'staff' | 'admin' | 'simple' | 'blank'
    title?: string
  }
}
