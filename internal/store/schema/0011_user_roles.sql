-- Schema version 11: the role of a user and the addresses its token may connect from.
--
-- role is member or admin. Existing rows become member, which is also the default for a new
-- user. The user local stays a member: it has no token, and a connection without one is not
-- an administrator. Only the administration commands change a role.
--
-- user_allowed_sources is the whole allow list of one user. No row means the token may be used
-- from any address. prefix is a canonical CIDR (the network address, lowercase; a single
-- address is stored as /32 or /128). The rows are deleted with the user. The canonical form
-- is decided in Go (package netsrc) before insert: SQL only stores the text.

ALTER TABLE users ADD COLUMN role TEXT NOT NULL DEFAULT 'member' CHECK (role IN ('member', 'admin'));

CREATE TABLE user_allowed_sources (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    prefix  TEXT    NOT NULL, -- canonical CIDR
    PRIMARY KEY (user_id, prefix)
) STRICT, WITHOUT ROWID;
