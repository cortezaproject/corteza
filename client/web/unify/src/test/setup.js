import { enableAutoUnmount } from '@vue/test-utils'
import { afterEach } from 'vitest'
import { useSteadyClock } from '@planetcrust/human-test-utils/src/clock/index'

// The system clock may step back under a test; see the helper.
useSteadyClock()

// A component left mounted keeps its timers; the expression editor's linter
// fires 750 ms later into a window the environment has already closed.
enableAutoUnmount(afterEach)
