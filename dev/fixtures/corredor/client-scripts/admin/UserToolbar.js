export default {
  label: 'User toolbar (client)',
  description: 'Sits in the user editor toolbar and logs the user',

  triggers({ on }) {
    return on('manual')
      .for('system:user')
      .uiProp('app', 'admin')
      .uiProp('page', 'user/editor')
      .uiProp('slot', 'toolbar')
  },

  exec({ $user }) {
    console.info('Corredor fixture: user toolbar', $user.handle)
  },
}
