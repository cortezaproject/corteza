export default {
  label: 'User list hello (client)',
  description: 'Sits in the user list toolbar',

  triggers({ on }) {
    return on('manual')
      .for('system')
      .uiProp('app', 'admin')
      .uiProp('page', 'user/list')
      .uiProp('slot', 'toolbar')
  },

  exec() {
    console.info('Corredor fixture: user list hello')
  },
}
