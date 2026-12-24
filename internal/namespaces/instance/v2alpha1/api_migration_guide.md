# Migration guide

## Arguments that change name

`type` -> `server-type`
`admin-password-encryption-ssh-key-id` -> `windows-rdp-ssh-key-id`


Notes:
- `security-group-id` is now inside the `public-network-interface` object.


## Server delete

- `with-volumes`: default=all --> new default = ??
  - none: delete-all-volumes=false
  - local: 
  - block:
  - root: will remove only the volume at index 0
  - all:
    -> Keep in mind that SBS volumes deletion is not yet supported by `delete-all-volumes`, but `with-volumes` will delete them.
- `with-ip`:  default=false
  - `true`: use `delete-all-ips=true` instead to delete all server IPs.
  - `false`: use `delete-all-ips=false` or leave empty as it is the default behavior.
- `force-shutdown`: it is not possible to force shutdown a server in v2.