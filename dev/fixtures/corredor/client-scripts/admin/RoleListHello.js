export default {
  label: 'Role list hello (client)',
  description: 'Sits in the role list toolbar',

  triggers({ on }) {
    return on('manual')
      .for('system')
      .uiProp('app', 'admin')
      .uiProp('page', 'role/list')
      .uiProp('slot', 'toolbar')
  },

  exec() {
    console.info('Corredor fixture: role list hello')
  },
}
