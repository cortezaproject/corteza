// Modules that ship without type declarations.

declare module 'primevue/toasteventbus' {
  const bus: {
    on(type: string, handler: (event: any) => void): void
    off(type: string, handler: (event: any) => void): void
    emit(type: string, event?: any): void
  }
  export default bus
}
