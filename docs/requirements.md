# MVP requirements

## Scope

The app tracks attendance for one organization. See the [glossary](glossary.md) for roles and attendance terms.

## What employees can do

All employees can sign in and out, view their profile, clock in and out, check their current status, and review their monthly attendance history and total working hours.

**Staff** can only view their own attendance.

**Managers** can also list members of teams they manage and view those members’ current status, attendance history, and monthly working hours.

**Admins** can also:

- Create and update employee accounts in the app, assign roles, and activate or deactivate accounts.
- Create and update teams, add or remove members, and assign or remove managers.
- View attendance across the organization and close an open entry if someone forgot to clock out.

## Business rules

### Accounts and teams

- Creating an employee sets up both a sign-in account and an employee profile. Employees set their password on first sign-in.
- If the username or email is already in use, creation fails and the existing account stays unchanged. Updating an employee is a separate action.
- Deactivation ends active sessions and blocks sign-in. Attendance history is retained.
- Each employee has exactly one role and belongs to at most one team.
- Each team has at most one manager. A manager can oversee multiple teams without being a member of them.

### Attendance

- Employees can clock in and out multiple times a day. They can have only one open entry at a time and can clock out only if one is open.
- The server records the time when employees clock in or out.
- An entry can span midnight. Its full duration counts toward the clock-in date in `Asia/Ho_Chi_Minh`, even across months.
- Only completed entries count toward working hours.
- To close a missed clock-out, an admin must provide the actual end time and a reason. The app records who closed the entry, when, and why.

## Out of scope

Public registration, editing completed entries, correction requests and approvals, shift scheduling, lateness and overtime tracking, leave, payroll, location restrictions, and support for multiple organizations.
