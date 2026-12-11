import { ref } from 'vue'

// Tiny hash router: #/u/<user>, #/o/<org>, #/s/<query>, #/r/<owner>/<repo>, #/r/<owner>/<repo>/stats
export const route = ref(parse())
window.addEventListener('hashchange', () => (route.value = parse()))

function parse() {
  return location.hash.replace(/^#\/?/, '').split('/').filter(Boolean).map(decodeURIComponent)
}

export function go(...parts: string[]) {
  location.hash = '/' + parts.map(encodeURIComponent).join('/')
}
