<template>
  <i
    v-if="PRIME_ICONS[name]"
    :class="['pi', PRIME_ICONS[name], 'c-editor-toolbar-icon']"
    aria-hidden="true"
  />
  <span
    v-else
    :class="['c-editor-toolbar-icon', 'c-editor-toolbar-letter', `is-${name}`]"
    aria-hidden="true"
  >
    {{ LETTERS[name] }}
  </span>
</template>

<script setup lang="ts">
// An editor toolbar's icon, 13 px: a PrimeIcons glyph where the set has one,
// else the letter or mark the action stands for, as H1 and the colour A are.
defineOptions({ name: 'EditorToolbarIcon' })

defineProps<{ name: string }>()

const PRIME_ICONS: Record<string, string> = {
  code: 'pi-code',
  listUl: 'pi-list',
  listCheck: 'pi-list-check',
  alignLeft: 'pi-align-left',
  alignCenter: 'pi-align-center',
  alignRight: 'pi-align-right',
  alignJustify: 'pi-align-justify',
  table: 'pi-table',
  link: 'pi-link',
  clear: 'pi-eraser',
}

const LETTERS: Record<string, string> = {
  bold: 'B',
  italic: 'I',
  underline: 'U',
  strike: 'S',
  quote: '“',
  paragraph: '¶',
  heading: 'H',
  listOl: '1.',
}
</script>

<style>
.c-editor-toolbar-icon {
  flex-shrink: 0;
  font-size: 0.875rem;
  width: 0.875rem;
  height: 0.875rem;
  line-height: 0.875rem;
}

.c-editor-toolbar-letter {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: auto;
  min-width: 0.875rem;
  font-size: 0.9375rem;
  font-weight: 600;
}

.c-editor-toolbar-letter.is-italic {
  font-style: italic;
}

.c-editor-toolbar-letter.is-underline {
  text-decoration: underline;
  text-underline-offset: 2px;
}

.c-editor-toolbar-letter.is-strike {
  text-decoration: line-through;
}

.c-editor-toolbar-letter.is-quote {
  font-size: 1.375rem;
  line-height: 1;
  padding-top: 0.4rem;
}
</style>
