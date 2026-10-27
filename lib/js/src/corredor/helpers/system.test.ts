import { describe, it, beforeEach } from 'mocha'
import { expect } from 'chai'
import { stubObject, StubbedInstance } from 'ts-sinon'
import SystemHelper from './system'
import { User, Role, Notification, Reminder } from '../../system/'
import { System as SystemAPI } from '../../api-clients'
import { kv } from './shared'

describe('system', () => {
  describe('supporting functions', () => {
    describe('resolving user', () => {
      let h: StubbedInstance<SystemHelper>

      beforeEach(() => {
        h = stubObject<SystemHelper>(new SystemHelper({ SystemAPI: new SystemAPI({}) }), [
          'findUsers',
          'findUserByID',
          'findUserByEmail',
          'findUserByHandle',
        ])
      })

      it('should return first valid user without invoking the API', async () => {
        const u = new User({ userID: '444' })
        expect(await h.resolveUser(undefined, null, false, 0, '', u)).to.deep.equal(u)
        expect(h.findUserByID.notCalled, 'findUserByID call not expected').true
        expect(h.findUserByEmail.notCalled, 'findUserByEmail call not expected').true
        expect(h.findUserByHandle.notCalled, 'findUserByHandle call not expected').true
      })

      it('should resolve user ID and invoke the API', async () => {
        const u = new User({ userID: '444' })
        h.findUserByID.resolves(u)
        expect(await h.resolveUser(u.userID)).to.deep.equal(u)
        expect(h.findUserByID.calledOnceWith(u.userID), 'findUserByID call expected').true
        expect(h.findUserByEmail.notCalled, 'findUserByEmail call not expected').true
        expect(h.findUserByHandle.notCalled, 'findUserByHandle call not expected').true
      })

      it('should resolve handle', async () => {
        const u = new User({ handle: 'user-handle' })

        h.findUserByHandle.resolves(u)
        expect(await h.resolveUser(u.handle)).to.deep.equal(u)
        expect(h.findUserByHandle.calledOnceWith(u.handle), 'findUserByHandle call expected').true
        expect(h.findUserByID.notCalled, 'findUserByID call not expected').true
        expect(h.findUserByEmail.notCalled, 'findUserByEmail call not expected').true
      })

      it('should resolve numeric handle (first by ID then fallback to handle)', async () => {
        const u = new User({ handle: '42' })

        h.findUserByID.rejects()
        h.findUserByHandle.resolves(u)
        expect(await h.resolveUser(u.handle)).to.deep.equal(u)
        expect(h.findUserByID.calledOnceWith(u.handle), 'findUserByID call expected').true
        expect(h.findUserByHandle.calledOnceWith(u.handle), 'findUserByHandle call expected').true
        expect(h.findUserByEmail.notCalled, 'findUserByEmail call not expected').true
      })

      it('should resolve numeric handle (first by ID then fallback to handle)', async () => {
        const u = new User({ email: 'foo@bar.baz' })

        h.findUserByEmail.resolves(u)
        expect(await h.resolveUser(u.email)).to.deep.equal(u)
        expect(h.findUserByEmail.calledOnceWith(u.email), 'findUserByEmail call expected').true
        expect(h.findUserByID.notCalled, 'findUserByID call not expected').true
        expect(h.findUserByHandle.notCalled, 'findUserByHandle call not expected').true
      })
    })

    it.skip('resolving role')
  })

  describe('helpers', () => {
    let h: SystemHelper
    let systemApiStub: StubbedInstance<SystemAPI>

    beforeEach(() => {
      systemApiStub = stubObject<SystemAPI>(new SystemAPI({}))

      h = new SystemHelper({
        SystemAPI: systemApiStub,
      })
    })

    describe('user finding', () => {
      it('handles string filter', async () => {
        systemApiStub.userList.resolves({ set: [new User()] })
        await h.findUsers('filter')
        expect(systemApiStub.userList.calledOnceWith({ query: 'filter' }))
      })

      it('returns valid object', async () => {
        systemApiStub.userList.resolves({ set: [new User()] })
        expect((await h.findUsers()).set[0]).is.instanceOf(User)
      })
    })

    describe('user finding by ID', () => {
      it('returns valid object', async () => {
        systemApiStub.userRead.resolves(kv(new User()))
        expect(await h.findUserByID('1234')).is.instanceOf(User)
      })
    })

    describe('user saving', () => {
      it('should create new', async () => {
        const u = new User()

        systemApiStub.userCreate.resolves(kv(u))

        await h.saveUser(u)

        expect(systemApiStub.userCreate.calledOnceWith(kv(u)))
      })

      it('should update existing', async () => {
        const u = new User({ userID: '555' })

        systemApiStub.userUpdate.resolves(kv(u))

        await h.saveUser(u)

        expect(systemApiStub.userUpdate.calledOnceWith(kv(u))).true
      })
    })

    describe('user deleting', () => {
      it('should delete existing user', async () => {
        const u = new User({ userID: '222' })

        systemApiStub.userDelete.resolves(kv(u))

        await h.deleteUser(u)

        expect(systemApiStub.userDelete.calledOnceWith({ userID: u.userID })).true
      })

      it('should not delete fresh user', async () => {
        const user = new User()

        systemApiStub.userDelete.resolves()

        await h.deleteUser(user)

        expect(systemApiStub.userDelete.notCalled).true
      })
    })

    describe('roles finding', () => {
      it('handles string filter', async () => {
        systemApiStub.roleList.resolves({ set: [new Role()] })
        await h.findRoles('filter')
        expect(systemApiStub.roleList.calledOnceWith({ query: 'filter' }))
      })

      it('returns valid object', async () => {
        systemApiStub.roleList.resolves({ set: [new Role()] })
        expect((await h.findRoles()).set[0]).is.instanceOf(Role)
      })
    })

    describe('roles finding by id', () => {
      it('returns valid object', async () => {
        systemApiStub.roleRead.resolves(kv(new Role()))

        expect(await h.findRoleByID('1234')).is.instanceOf(Role)
        expect(systemApiStub.roleRead.calledOnce).true
      })
    })

    describe('role saving', () => {
      it('should create new', async () => {
        const role = new Role()

        systemApiStub.roleCreate.resolves(kv(role))

        await h.saveRole(role)

        expect(systemApiStub.roleCreate.calledOnceWith(kv(role))).true
      })

      it('should update existing', async () => {
        const role = new Role({ roleID: '555' })

        systemApiStub.roleUpdate.resolves(kv(role))

        await h.saveRole(role)

        expect(systemApiStub.roleUpdate.calledOnceWith(kv(role))).true
      })
    })

    describe('role deleting', () => {
      it('should delete existing role', async () => {
        const role = new Role({ roleID: '222' })

        systemApiStub.roleDelete.resolves()

        await h.deleteRole(role)

        expect(systemApiStub.roleDelete.calledOnceWith({ roleID: '222' })).true
      })

      it('should not delete fresh role', async () => {
        const role = new Role()

        systemApiStub.roleDelete.resolves()

        await h.deleteRole(role)

        expect(systemApiStub.roleDelete.notCalled).true
      })
    })

    describe('role membership ', () => {
      it('should add user to given role', async () => {
        const role = new Role({ roleID: '222' })
        const user = new User({ userID: '444' })

        systemApiStub.roleMemberAdd.resolves()

        await h.addUserToRole(user, role)
        expect(systemApiStub.roleMemberAdd.calledOnceWith({ roleID: '222', userID: '444' })).true
      })

      it('should remove user from given role', async () => {
        const role = new Role({ roleID: '222' })
        const user = new User({ userID: '444' })

        systemApiStub.roleMemberRemove.resolves()

        await h.removeUserFromRole(user, role)

        expect(systemApiStub.roleMemberRemove.calledOnceWith({ roleID: '222', userID: '444' })).true
      })
    })

    describe('asking an agent', () => {
      it('resolves a handle, sends the prompt and returns the answer', async () => {
        systemApiStub.agentList.resolves({ set: [{ agentID: '700', handle: 'triage' }] })
        systemApiStub.agentExec.resolves({ output: 'All good', status: 'complete' })

        expect(await h.askAgent('triage', 'How is it?')).to.equal('All good')
        expect(systemApiStub.agentList.calledOnceWith({ handle: 'triage', limit: 1 })).true
        expect(systemApiStub.agentExec.firstCall.args[0]).to.deep.equal({
          agentID: '700',
          input: 'How is it?',
          conversationID: undefined,
          context: undefined,
        })
      })

      it('leaves an agent ID alone and continues a conversation', async () => {
        systemApiStub.agentExec.resolves({ output: 'Yes', status: 'complete' })

        await h.askAgent({ agentID: '700' }, 'And then?', { conversation: '900' })
        expect(systemApiStub.agentList.notCalled).true
        expect(systemApiStub.agentExec.firstCall.args[0]).to.include({
          agentID: '700',
          conversationID: '900',
        })
      })

      it('hands a record over as the caller context', async () => {
        systemApiStub.agentExec.resolves({ output: '', status: 'complete' })

        await h.askAgent('700', 'Summarise', {
          record: {
            recordID: '10',
            moduleID: '20',
            namespaceID: '30',
            values: [
              { name: 'Name', value: 'Acme' },
              { name: 'Stage', value: 'Won' },
            ],
          },
        })

        expect(systemApiStub.agentExec.firstCall.args[0].context).to.deep.equal({
          namespaceID: '30',
          moduleID: '20',
          recordID: '10',
          recordValues: { Name: 'Acme', Stage: 'Won' },
        })
      })

      it('throws when the run waits on an approval', async () => {
        systemApiStub.agentExec.resolves({
          output: 'I would like to',
          status: 'awaiting_approval',
          conversationID: '901',
          pendingApproval: { tool: 'compose_record_delete', title: 'Delete record' },
        })

        const err = await h.askAgent('700', 'Clean up').then(
          () => expect.fail('expected the run to throw'),
          e => e,
        )

        expect(err.message).to.contain('approval').and.contain('Delete record')
        expect(err.conversationID).to.equal('901')
      })

      it('throws when the agent is not found', async () => {
        systemApiStub.agentList.resolves({ set: [] })

        await h.askAgent('nope', 'Hi').then(
          () => expect.fail('expected the lookup to fail'),
          e => expect(e.message).to.equal('agent not found'),
        )
        expect(systemApiStub.agentExec.notCalled).true
      })

      it('passes a failed run on', async () => {
        systemApiStub.agentExec.rejects(new Error('provider unreachable'))

        await h.askAgent('700', 'Hi').then(
          () => expect.fail('expected the run to fail'),
          e => expect(e.message).to.equal('provider unreachable'),
        )
      })
    })

    describe('notifying', () => {
      it('resolves each user and sends one simple notification per user', async () => {
        systemApiStub.userRead.resolves(kv(new User({ userID: '444' })))
        systemApiStub.userList.resolves({ set: [new User({ userID: '445', handle: 'jane' })] })
        systemApiStub.notificationCreate.callsFake(a => Promise.resolve({ ...a }))

        const out = await h.notify(['444', 'jane', new User({ userID: '446' })], {
          title: 'Quote approved',
          link: '/compose',
        })

        expect(out).to.have.length(3)
        out.forEach(n => expect(n).to.be.instanceOf(Notification))
        expect(systemApiStub.notificationCreate.args.map(a => a[0].recipient)).to.deep.equal([
          '444',
          '445',
          '446',
        ])
        expect(systemApiStub.notificationCreate.firstCall.args[0]).to.deep.include({
          kind: 'simple',
          config: { simple: { title: 'Quote approved', description: '', link: '/compose' } },
        })
      })

      it('sends a record notification for a record', async () => {
        systemApiStub.notificationCreate.resolves({})

        await h.notify(new User({ userID: '444' }), {
          recordID: '10',
          moduleID: '20',
          namespaceID: '30',
        })

        const { kind, config } = systemApiStub.notificationCreate.firstCall.args[0]
        expect(kind).to.equal('record')
        expect((config as { record: object }).record).to.include({
          title: 'Record 10',
          recordID: '10',
          moduleID: '20',
          namespaceID: '30',
        })
      })

      it('refuses a notification without a title', async () => {
        await h.notify(new User({ userID: '444' }), { title: '' }).then(
          () => expect.fail('expected a refusal'),
          e => expect(e.message).to.contain('title'),
        )
        expect(systemApiStub.notificationCreate.notCalled).true
      })
    })

    describe('reminding', () => {
      it('creates a reminder about the user at the given time', async () => {
        systemApiStub.userList.resolves({ set: [new User({ userID: '445', email: 'jane@x.tld' })] })
        systemApiStub.reminderCreate.callsFake(a => Promise.resolve({ ...a }))

        const at = new Date('2026-11-03T09:00:00Z')
        const r = await h.remind('jane@x.tld', at, 'Call back')

        expect(r).to.be.instanceOf(Reminder)
        expect(systemApiStub.reminderCreate.firstCall.args[0]).to.deep.equal({
          resource: 'system:user:445',
          assignedTo: '445',
          payload: { title: 'Call back' },
          remindAt: '2026-11-03T09:00:00.000Z',
        })
      })

      it('points a reminder at a record', async () => {
        systemApiStub.reminderCreate.resolves({})

        await h.remind(
          new User({ userID: '444' }),
          '2026-11-03T09:00:00Z',
          { title: 'Renewal', notes: 'Send the quote' },
          { record: { recordID: '10' } },
        )

        expect(systemApiStub.reminderCreate.firstCall.args[0]).to.deep.include({
          resource: 'compose:record:10',
          payload: { title: 'Renewal', notes: 'Send the quote' },
        })
      })

      it('refuses a time it cannot read', async () => {
        await h.remind(new User({ userID: '444' }), 'someday', 'x').then(
          () => expect.fail('expected a refusal'),
          e => expect(e.message).to.contain('invalid time'),
        )
        expect(systemApiStub.reminderCreate.notCalled).true
      })
    })
  })
})
