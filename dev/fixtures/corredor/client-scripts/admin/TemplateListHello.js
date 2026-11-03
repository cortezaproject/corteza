export default {
  label: 'Template list hello (client)',
  description: 'Sits in the template list toolbar',

  triggers({ on }) {
    return on('manual')
      .for('system')
      .uiProp('app', 'admin')
      .uiProp('page', 'template/list')
      .uiProp('slot', 'toolbar')
  },

  exec() {
    console.info('Corredor fixture: template list hello')
  },
}
