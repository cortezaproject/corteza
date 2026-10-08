import { enableAutoUnmount } from '@vue/test-utils'
import { afterEach } from 'vitest'

// A component left mounted keeps its timers; the expression editor's linter
// fires 750 ms later into a window the environment has already closed.
enableAutoUnmount(afterEach)
