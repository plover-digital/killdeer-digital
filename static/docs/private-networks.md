# Private networks (beta)

A private network connects your VMs to each other over addresses that are
not reachable from the Internet. Private networking is a **beta** and is
**free**: you pay nothing for a network or for private addresses. VMs cost
what they always cost (see [Billing](#billing)).

What to expect:

- A network is isolated. Only VMs you attach can use it, and other accounts
  can never reach it, even when they use the same address range.
- A VM created inside a network is **private-only**: it has no public
  address and no route to the Internet. Nothing reaches the Internet from a
  network until you add a [gateway](#gateways-and-internet-access), and the
  gateway is a VM you own, configure and firewall yourself.
- Killdeer does not change anything inside a VM after it is created.
  Attaching a VM later adds a virtual network interface and nothing else; you
  configure the interface in the guest. `network profile` prints exactly what
  to apply.
- Private traffic travels between the machines your VMs run on. It never
  passes through Killdeer's public router, and private ranges are never
  announced to the Internet.

Every command below is an SSH command at your Killdeer account, for example
`ssh you@killdeer.plover.digital network list`. The examples leave the
`ssh you@killdeer.plover.digital` part out. Names and addresses are examples.

## Before you start

- Your account must be verified, as for creating a VM.
- A VM can join a network if it is private-only, or if its public addresses
  are **routed**: an IPv4 `/32`, an IPv6 `/128`, or both. New VMs get routed
  addresses.
- A VM with a delegated IPv6 prefix (`--ipv6-prefix-len /64` and similar)
  cannot attach. Neither can an older VM whose public address is on-link (the
  VMs that `add-ipv4` and `add-ipv6` apply to). Create a new VM instead.
- A VM must be stopped when you attach or detach it.

## Quick start

Two VMs that talk privately, one of them with no public address:

```text
network create backend
create web micro ubuntu
create database micro rocky --network backend
stop web
network attach backend web
start web
start database
network show backend
```

Wait until `status web` shows the new VM running before `stop web`; while it
is still being created, `stop` answers that the VM has a pending action.

`create web micro ubuntu` makes an ordinary public VM. Stop it and wait until
`status web` shows it stopped before attaching.
`create database ... --network backend` makes a private-only VM, stopped,
already configured for the network.

`network show backend` then prints something like:

```text
Network: backend
Family: ipv4
CIDRs: 10.0.0.0/24
MTU: 1500
Gateway: none (fully private)
State: present
DHCP: IPv4, served from 10.0.0.2
  database: [10.0.0.10/32]  (ready)
  web: [10.0.0.11/32]  (ready)
```

The addresses, the MTU and the `DHCP:` line are examples; what
`network show` prints for your network is what applies.

When the `DHCP:` line is there, Ubuntu configures the new interface by DHCP
on its own, and `web` can now reach `database` at `10.0.0.10`. When there is
no `DHCP:` line, or the image leaves a new interface down, print the static
configuration and apply it inside `web`:

```text
network profile backend web
```

[Configuring an attached VM](#configuring-an-attached-vm) says how to apply
it on each image.

## Creating and inspecting networks

```text
network create backend
network create services --dual
network create storage --ipv4 --cidr 10.20.0.0/24
network create lab --ipv6
network list
network show backend
```

`network create` answers:

```text
Network 'backend' created. Run 'network show backend' or 'network attach backend <vm>'.
Private networking is a free beta. Guide: https://killdeer.digital/docs/private-networks
```

`network list` prints one line per network:

```text
backend: 2 members, gateway none (fully private) (present)
```

Network names follow VM naming rules: 1 to 20 letters, numbers and hyphens,
starting and ending with a letter or number.

A network's address family, ranges, MTU and DHCP setting are fixed when it is
created. To change one, create another network and move your VMs.

### Address families and ranges

| Option | Network carries |
| --- | --- |
| `--ipv4` (default) | IPv4 |
| `--ipv6` | IPv6 |
| `--dual` | both |

**IPv4.** Each network is one `/24`. Without `--cidr` you get the lowest
`10.x.y.0/24` your account is not using, starting at `10.0.0.0/24`. With
`--cidr` you choose any `/24` inside the private ranges `10.0.0.0/8`,
`172.16.0.0/12` or `192.168.0.0/16`, written as its network address (for
example `10.20.0.0/24`).

Inside the `/24`:

| Address | Use |
| --- | --- |
| `.1` | The gateway address. Only the network's gateway VM can use it. |
| `.2` | Reserved. On a DHCP network the DHCP server answers from it. |
| `.3` to `.9` | Reserved; never given to a VM. |
| `.10` to `.254` | Members: 245 addresses. Addresses never given out go first, lowest first; after that, [released ones](#addresses-of-vms-that-leave). |

**IPv6.** Killdeer assigns the network a unique-local `/64` (an `fd…`
prefix); you cannot choose it. `<prefix>::1` is the gateway address.

**Overlap.** Two networks on your account cannot overlap, including one that
is still being deleted; `network create` refuses with the name of the network
in the way. Different accounts can use the same range, because networks are
isolated from each other. If you plan to reach a network from your office or
a mesh VPN, pick a range that does not collide with the networks on that
side.

**Fixed addresses.** Killdeer assigns each VM one address per family in each
network it joins, and shows it in `network show`. A VM can only send from
that address and its interface's MAC address. Extra addresses, floating
addresses and a changed MAC do not work on a private interface. Only the
gateway may also use the gateway address and forward traffic from elsewhere.

### MTU

Every private interface in a network uses the network's MTU. It is set when
the network is created, from what the platform can carry at that moment, and
never changes afterwards. **`network show` prints it, and that line is the
authority.** Networks created now get **1500**; networks created before
8 December 2026 have **1380**.

The virtual interface carries the right MTU already, DHCP offers it, and the
profile sets it, so you normally have nothing to do. If you configure an
interface by hand, set its MTU to the value `network show` prints.

## Adding VMs to a network

### Creating a private-only VM

```text
create database micro rocky --network backend
```

```text
Private-only VM 'database' created in 'backend' with no public address. Normal compute billing applies. Run 'start database' when ready.
```

The VM is created stopped, with one interface in `backend`. Killdeer writes
that interface's static configuration when it builds the VM, so it works at
first boot with no further step. It uses the same current image an ordinary
`create` uses.

- The current Rocky, Fedora, Ubuntu, Debian, Arch, NixOS and Alpine images
  are supported. Void is not: create a public Void VM and attach it. Support
  is decided per image revision, so an older revision that you name
  explicitly may be refused even though the current one works.
- The command takes exactly a name, size, image and `--network <name>`.
  Public-address options and `--disk` cannot be combined with it; the VM gets
  the default boot disk.
- The VM counts toward your VM limit (`billing limits`) and gets your
  account's SSH keys like any other VM.
- With no gateway in the network it has no default route and no DNS
  resolvers. With a gateway it is given a default route through the gateway
  and public resolvers; see [DNS](#dns).

To log in to a private-only VM, connect through a VM that has a public
address and is in the same network, for example
`ssh -J <user>@<public VM> <user>@10.0.0.10`, or through your
[mesh gateway](#reaching-a-network-from-your-own-devices). The serial
console (`console database`, Ctrl+] to leave) does not depend on the network.

### Attaching an existing VM

```text
stop web
network attach backend web
start web
```

```text
VM 'web' attached to 'backend': [10.0.0.11/32]
The virtual interface is added at the VM's next start. Nothing inside the VM is changed.
This network serves its IPv4 configuration by DHCP. If the guest runs a DHCP client on the new interface it needs no setup;
otherwise run 'network profile backend web' for configuration to apply in the guest.
```

Wait for the VM to stop before attaching. The new interface appears the next
time the VM starts. The VM keeps its public addresses, default route and
resolvers; a private network never replaces them on a public VM.

A VM can join up to 8 networks and gets a separate interface in each. A
private-only VM can be attached to further networks the same way.

### Configuring an attached VM

Killdeer does not reach into a running or stopped guest, so an interface
added by `network attach` is yours to configure. There are two ways, and
both give the VM the same address.

**DHCP (IPv4).** Check the `DHCP:` line in `network show`. A network that
has the line serves its IPv4 configuration by DHCP; networks with IPv4
created now do. A network without the line does not serve DHCP, and never
will: use the static profile. On a DHCP network each member is always
offered the one address Killdeer shows for it. Whether the guest asks
depends on the image:

| Image | An interface added by `network attach` | Works with no change in the guest |
| --- | --- | --- |
| Rocky 10.3 | NetworkManager creates a connection and runs DHCP | Yes |
| Fedora 45 | NetworkManager creates a connection and runs DHCP | Yes |
| Ubuntu 26.04 | systemd-networkd runs DHCP | Yes |
| Debian 13 | Left down | No: apply the profile |
| Arch Linux | Left down | No: apply the profile |
| Alpine 3.25 | Left down | No: apply the profile |
| NixOS 26.11 | Left down | No: apply the profile |
| Void Linux | Left down | No: apply the profile |

On the images that leave the interface down, either apply the profile below
or enable the guest's own DHCP client on the new interface.

**Static profile (IPv4 and IPv6).**

```text
network profile backend web
```

prints the configuration for that VM's interface in that network, in the
format the VM's image uses:

| Image | Format | How to apply |
| --- | --- | --- |
| Rocky, Fedora | `networkmanager` | Save the keyfile under `/etc/NetworkManager/system-connections/` with a name ending in `.nmconnection` (mode 600, owned by root), then `nmcli connection reload` and `nmcli connection up <id>`, where `<id>` is the `id=` line of the keyfile |
| Ubuntu, Debian, Arch, NixOS | `networkd` | Save the file at the path its header names under `/etc/systemd/network/`, then `networkctl reload` |
| Alpine | `openrc` | Run the printed commands once as root; they install a boot script in `/etc/local.d/` and enable the `local` service. Set resolvers yourself (below) |
| Void, anything else | `ip` | Run the printed commands as root at each boot. Set resolvers yourself (below) |

Add `--format networkmanager|networkd|openrc|ip` to print another format,
for example after you changed the guest's network manager. The first three
survive a reboot. The `ip` commands do not, so run them from a boot script.
For the interface a private-only VM was created with, only some formats are
allowed; see
[Later changes to a VM created inside a network](#later-changes-to-a-vm-created-inside-a-network).

**Resolvers in the `openrc` and `ip` formats.** The `networkmanager` and
`networkd` profiles set the member's resolvers when it has any. The `openrc`
and `ip` profiles only print them, in a comment line that starts
`# Resolvers for /etc/resolv.conf:`. Applying those commands does not
configure DNS: put the listed addresses in `/etc/resolv.conf`, or in
whatever manages it in your guest, yourself.

You need the profile when:

- the image leaves the new interface down (the table above);
- the network carries IPv6. IPv6 on private networks is static only: there
  is no DHCPv6 and there are no router advertisements, so nothing configures
  an IPv6 address for you;
- `network show` prints no `DHCP:` line for the network. Such a network
  does not serve DHCP and stays static;
- the VM is the network's gateway, which needs the gateway address as well;
- you simply prefer static configuration. It works on a DHCP network too.

On Rocky and Fedora, NetworkManager has usually brought the new interface up
by DHCP before you install the keyfile. `nmcli connection reload` alone does
not switch a running interface to the new profile: it takes over when you run
`nmcli connection up <id>`, or at the next reboot.

Find each interface by the MAC address in its profile, not by name or
position. The Rocky and Fedora images name interfaces `enp1s0`, `enp2s0` and
so on, and a VM's private interfaces are not ordered by when you attached
them.

### DHCP in detail

On a DHCP network Killdeer answers each member's request with that member's
own fixed address. Addresses are still assigned when you attach or create a
VM and never change; DHCP only delivers them.

- Every member is offered its **address**, prefix length and the network's
  **MTU**.
- A **private-only** VM on a network whose gateway has public IPv4 is also
  offered the **default route** through the gateway and **resolvers**.
- A VM that has its own public address is offered **no default route and no
  resolvers**, so its public connectivity is untouched. The gateway VM is
  one of these.
- The gateway address `.1` is not served by DHCP. The gateway VM always
  needs its profile.

The lease lasts 24 hours. The server asks clients to renew after one hour
and to rebind after 21 hours. A change to the route or resolvers, for
example after you add a gateway, reaches a running guest only when its DHCP
client next renews. When that happens is up to the client: many follow the
one-hour request, some keep their own timing, so do not count on a fixed
delay. To pick up a change at once, reboot the guest or restart its DHCP
client on the interface. The DHCP server is the network's `.2` address.
Nothing else can answer DHCP: a member cannot act as a DHCP server.

DHCP serves IPv4 only. On a dual-stack network, configure IPv6 with
`network profile`.

### Later changes to a VM created inside a network

A VM created with `--network` was configured statically at creation and
keeps that configuration. Adding, replacing or removing the network's gateway
does not rewrite it. Run `network profile backend database` to see what
applies now, and apply it yourself:

- On **Rocky and Fedora** the profile replaces the creation-time connection.
  It is named `killdeer-primary`, so install it as
  `/etc/NetworkManager/system-connections/killdeer-primary.nmconnection`
  (mode 600), then run `nmcli connection reload` and
  `nmcli connection up killdeer-primary`. The change then survives a reboot.
- On **Alpine** the profile is a boot script that runs after the interface
  is brought up, and keeps the change across reboots.
- On the **other images** cloud-init wrote the interface's configuration at
  creation, and the profile is printed as `ip` commands. They apply the
  current routes until the next reboot. To keep a change, edit the network
  file cloud-init wrote in the guest.

For this one interface `network profile --format` is restricted, so that a
second configuration never competes with the one written at creation. Rocky
and Fedora accept only `networkmanager`; Alpine accepts `openrc` or `ip`;
the other images accept only `ip`. Any other format is refused with a
message naming the one to use. The `ip` and `openrc` output lists resolvers
in a comment only; set them yourself.

Interfaces in networks attached later have no such restriction, and their
profiles keep their own per-network names.

## Gateways and Internet access

A network starts fully private. A **gateway** is one of your own VMs,
attached with `--gateway`, that members route through. Killdeer reserves the
gateway address for it and tells private-only members to use it as their
default route. Everything the gateway then does with that traffic
(forwarding, NAT, firewalling, VPN) runs inside your VM and is your
responsibility.

```text
create router standard rocky
stop router
network attach backend router --gateway
start router
network profile backend router
```

Requirements:

- a stopped public VM with routed addresses (IPv4 `/32`, IPv6 `/128` or
  both), size **standard** or larger;
- one gateway per network. A VM can be the gateway of several networks;
- a VM that is already an ordinary member must be detached before it can be
  attached as gateway.

The gateway's profile carries its own address and the gateway address (`.1`,
`<prefix>::1`). Apply it before any setup script.

If the gateway is stopped or misconfigured, members lose Internet access but
keep reaching each other.

### Choosing a gateway setup

Killdeer prepares nothing inside the gateway. You choose a setup and run it
yourself. Name it when you attach the gateway:

```text
network attach backend router --gateway --setup tailscale
```

| Setup | What you get |
| --- | --- |
| `nat` (default) | Forwarding, outbound NAT and a basic firewall, so members reach the Internet. |
| `tailscale` | Everything in `nat`, plus the gateway joins your tailnet (or Headscale) as a subnet router. |
| `netbird` | Everything in `nat`, plus the gateway joins your NetBird network as a routing peer. |
| `none` | A blank gateway. Members route to it and it forwards nothing until you configure it by hand. |

Without `--setup` the command uses `nat`. The choice only decides which
steps you are shown after attaching; it is not stored, and you can print any
setup later:

```text
network gateway-setup backend router nat
network gateway-setup backend router tailscale
network gateway-setup backend router netbird
```

Each prints a root shell script. Start the gateway, apply its
`network profile`, then run the script once as root on the gateway. It is
safe to run again.

Setup scripts are available for **Rocky, Fedora, Ubuntu and Debian**
gateways. For another image, or a policy of your own, see
[Configuring a gateway by hand](#configuring-a-gateway-by-hand).

### The `nat` setup

The script enables forwarding, adds outbound NAT for the network's ranges
and installs a basic firewall on the gateway. Its rules are:

- **To the gateway itself.** Accepted: replies to connections the gateway
  opened; every ICMP and ICMPv6 message from anywhere (ping, and the rest of
  both protocols); SSH (TCP port 22) from anywhere; and anything whose
  source is inside one of the gateway's private ranges, provided it arrived
  on the interface that routes back to that source (a reverse-path check, so
  a packet from the Internet that claims a private source is dropped).
  Everything else is dropped.
- **Through the gateway.** Accepted: replies to connections already allowed;
  and new connections from a range that is translated (a family the network
  carries and the gateway has a public address in) to a destination
  **outside** every private range of this gateway, with the same
  reverse-path check. Everything else is dropped. That means nothing is
  forwarded from the Internet into a private network, and nothing new is
  forwarded from one of the gateway's private networks to another.
- **NAT.** Those same connections leave with the gateway's public address.

The `tailscale` and `netbird` setups add exceptions for the tunnel: the
client's UDP port is admitted, everything arriving from the tunnel interface
is accepted on the gateway, traffic is forwarded between the tunnel and the
private ranges in both directions, and what leaves through the tunnel is
translated to the gateway's tunnel address.

To forward a port from the Internet to a member you need two rules of your
own: the destination NAT rule, and a matching allowance in the forward chain.
Without the second, the forward chain drops the translated connection.

It keeps its rules in one nftables table of its own and survives a reboot. A
VM that is the gateway of several networks runs the script once per network;
each run adds to the same table. Each address family is translated only when
the network carries it and the gateway has a public address in it.

**The gateway's firewall is yours.** The script is a starting point: review
it, tighten it (for example, limit SSH to your own addresses) and keep the
gateway patched. Killdeer does not firewall your gateway for you. Members
behind the gateway are not reachable from the Internet unless you add port
forwarding yourself.

Put rules of your own for this table in a file of your own in
`/etc/nftables/killdeer-gateway.d/`, written as `add rule inet
killdeer_gateway …` lines, and reload with
`nft -f /etc/nftables/killdeer-gateway.nft`. The setup scripts load every
file in that directory at boot and each time one of them runs, and rewrite
only the files they created. A rule added with `nft add rule` alone is lost
at the next reload. Check that the reload reports no error: a mistake in
your file stops the whole table from loading.

### Reaching a network from your own devices

Use a mesh connector to reach private addresses from your laptop or office:

```text
network gateway-setup backend router tailscale
network gateway-setup backend router netbird
```

The script does everything the `nat` script does, installs the vendor's
client from the vendor's own package repository, and admits its tunnel
through the firewall. It then prints the one command you run yourself to
join your mesh (`tailscale up --advertise-routes=…`, also for Headscale, or
`netbird up --setup-key …`), together with the network's ranges. After
joining:

- **Tailscale or Headscale:** approve the routes the gateway advertises, in
  your admin console.
- **NetBird:** in your NetBird dashboard, add a network route for each of
  the printed ranges, with the gateway as the routing peer. The routes
  exist only once you add them.

Members need no change. A connector works even when the gateway's
public address family differs from the network's.

**Killdeer never receives, stores or passes on your mesh credentials.** You
enrol the gateway yourself, on the gateway, with your own key.

The mesh scripts trust only the vendor's repository signing key that Killdeer
has reviewed. The script downloads the key, compares its fingerprint with the
reviewed one, and stops before adding any repository or package if they
differ. It writes the repository definition itself rather than downloading
one. If a vendor replaces its key the script stops with a message until we
have reviewed the new key; tell support if you see it.

### Configuring a gateway by hand

Use this for the `none` setup, for an image without a setup script, or when
you want your own policy. First apply the gateway's `network profile`. Then,
as root on the gateway, the least a gateway needs for IPv4 is:

```sh
sysctl -w net.ipv4.ip_forward=1
nft add table ip nat
nft 'add chain ip nat postrouting { type nat hook postrouting priority srcnat; }'
nft add rule ip nat postrouting ip saddr 10.0.0.0/24 oifname eth0 masquerade
```

- Replace `10.0.0.0/24` with the network's range and `eth0` with the name of
  the gateway's **public** interface (`ip -br link`; the Rocky and Fedora
  images use `enp1s0`). A rule that names a missing interface never matches
  and reports no error.
- Install the `nft` tool first if the image lacks it (`dnf -y install
  nftables`, `apt-get install -y nftables`).
- These commands last until the gateway reboots. To keep them, put the
  `sysctl` setting in a file under `/etc/sysctl.d/` and load the rules at
  boot, as the NAT64 recipe below does.
- For IPv6, enable `net.ipv6.conf.all.forwarding=1` and add the same
  masquerade rule in an `ip6 nat` table for the network's `/64`.
- Make both permanent through the guest's own configuration: a file in
  `/etc/sysctl.d/`, and the nftables service's rule file with
  `systemctl enable nftables`.
- These commands add NAT only. Add a firewall: at least drop forwarding from
  the public interface into the private network except replies, and limit
  what the Internet may reach on the gateway itself. If firewalld runs in
  the guest, allow forwarding from the private interface there, or disable
  it and use nftables rules alone.

### Address families, default routes and resolvers

What a private-only member is told (by DHCP and in its profile) depends on
the network's family and on which public addresses the gateway has. Killdeer
itself never routes or translates; the right-hand columns say what your
gateway has to do.

| Network | Gateway's public addresses | Member default route | Member resolvers | IPv4 Internet | IPv6 Internet |
| --- | --- | --- | --- | --- | --- |
| IPv4 | IPv4, or both | `.1` | 1.1.1.1, 1.0.0.1 | NAT | not applicable |
| IPv4 | IPv6 only | none | none | none | none |
| IPv6 | IPv6 only | `<prefix>::1` | 2606:4700:4700::1111, ::1001 | none | NAT |
| IPv6 | both | `<prefix>::1` | 2606:4700:4700::64, ::6400 (DNS64) | NAT64 on your gateway | NAT |
| IPv6 | IPv4 only | `<prefix>::1` | `<prefix>::1` (a DNS64 resolver you run) | NAT64 on your gateway | none |
| dual | both | `.1` and `<prefix>::1` | both sets | NAT | NAT |
| dual | IPv4 only | `.1` and `<prefix>::1` | 1.1.1.1, 1.0.0.1 | NAT | none |
| dual | IPv6 only | `<prefix>::1` | 2606:4700:4700::1111, ::1001 | none | NAT |

Notes:

- The simplest working combinations are an IPv4 network behind a gateway
  with public IPv4, and a dual network behind a dual-stack gateway. The `nat`
  setup covers both completely.
- On a dual network behind an IPv4-only gateway, members still get an IPv6
  default route. IPv6 to the Internet fails until the gateway has public
  IPv6 or translates.
- An IPv4 network behind an IPv6-only gateway has no Internet access; use it
  for a gateway that is a bastion, VPN endpoint or reverse proxy.
- A gateway's public address family cannot be changed. To change it, attach
  a different VM as gateway.

**NAT64 and DNS64.** An IPv6-only network can reach IPv4-only sites when your
gateway runs a NAT64 translator for the well-known prefix `64:ff9b::/96`.
Members already send that prefix to the gateway. The `nat` setup does not
install one, and when the gateway has no public IPv6 at all the `nat` script
is refused, because plain NAT cannot help. The following was checked on a
Rocky 10 gateway with `tayga` from EPEL. Before you run it, replace two
things:

- `PUB=enp1s0` on the first line: set it to the name of the gateway's
  **public** interface, as `ip -br link` shows it. The Rocky and Fedora
  images use `enp1s0`; other images may use `eth0`. A masquerade rule that
  names the wrong interface never matches and reports no error.
- `<ula48>`: the first three groups of the network's prefix (for
  `fd12:3456:789a:1::/64` use `fd12:3456:789a:64::1`).

```sh
PUB=enp1s0
dnf -y install epel-release
dnf -y install tayga nftables
cat > /etc/sysctl.d/90-local-nat64.conf <<'EOF'
net.ipv4.ip_forward=1
net.ipv6.conf.all.forwarding=1
EOF
sysctl -p /etc/sysctl.d/90-local-nat64.conf
cat > /etc/tayga/default.conf <<EOF
tun-device nat64
ipv4-addr 192.168.255.1
ipv6-addr <ula48>:64::1
prefix 64:ff9b::/96
dynamic-pool 192.168.255.0/24
data-dir /var/lib/tayga
offlink-mtu 1500
EOF
cat > /etc/systemd/system/killdeer-nat64-tun.service <<'EOF'
[Unit]
Description=NAT64 TUN and routes
Before=tayga.service

[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=-/usr/sbin/tayga --config /etc/tayga/default.conf --mktun
ExecStart=/usr/sbin/ip link set nat64 up
ExecStart=/usr/sbin/ip route replace 192.168.255.0/24 dev nat64
ExecStart=/usr/sbin/ip -6 route replace 64:ff9b::/96 dev nat64
EOF
mkdir -p /etc/systemd/system/tayga.service.d
cat > /etc/systemd/system/tayga.service.d/killdeer-nat64.conf <<'EOF'
[Unit]
Requires=killdeer-nat64-tun.service
After=killdeer-nat64-tun.service
EOF
systemctl daemon-reload
systemctl enable --now tayga
cat > /etc/nftables/local-nat64-masquerade.nft <<EOF
add table ip local_nat64
delete table ip local_nat64
table ip local_nat64 {
  chain postrouting {
    type nat hook postrouting priority srcnat;
    ip saddr 192.168.255.0/24 oifname "$PUB" masquerade
  }
}
EOF
cat > /etc/systemd/system/local-nat64-masquerade.service <<'EOF'
[Unit]
Description=Masquerade NAT64 translator traffic
After=network-pre.target
[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=/usr/sbin/nft -f /etc/nftables/local-nat64-masquerade.nft
[Install]
WantedBy=multi-user.target
EOF
systemctl daemon-reload
systemctl enable --now local-nat64-masquerade.service
```

Set `offlink-mtu` to the network's MTU from `network show` (1500 here). The
translator's default is 1280, and it silently drops larger packets, so some
sites connect and then never answer. Forwarding is switched on from a file
in `/etc/sysctl.d/` so that it is still on after a reboot; the generated
setup for an IPv6-only network does not enable IPv4 forwarding.

The masquerade rule lives in a table of its own and is loaded by a small
service, so it is still there after the gateway reboots. A rule added with a
bare `nft add rule` command is lost at the next reboot.

Pick a translator pool (`192.168.255.0/24` here) that does not overlap your
private ranges.

**With the generated firewall.** If this gateway also runs a firewall from a
setup script (`nat`, `tailscale` or `netbird`, for this network or another
one), that firewall's forward chain drops the translator's traffic: new
connections from the translator's IPv4 pool are not from a translated
private range, and on a gateway without public IPv6 neither are the members'
connections to `64:ff9b::/96`. Allow both directions, to and from the
translator, in a file of your own beside the generated ones, then reload
(`<prefix>` is the network's `/64`):

```sh
cat > /etc/nftables/killdeer-gateway.d/local-nat64.nft <<'EOF'
add rule inet killdeer_gateway forward ip6 saddr <prefix>::/64 ip6 daddr 64:ff9b::/96 oifname "nat64" accept
add rule inet killdeer_gateway forward iifname "nat64" ip saddr 192.168.255.0/24 accept
EOF
nft -f /etc/nftables/killdeer-gateway.nft
```

Without a generated firewall these rules are not needed, but then nothing
filters the gateway: add a firewall as described under
[Configuring a gateway by hand](#configuring-a-gateway-by-hand).

When the gateway has public IPv4 only, members cannot reach a public
resolver, so they are pointed at `<prefix>::1` and you run a DNS64 resolver
there. With `unbound` on Rocky:

```sh
dnf -y install unbound
cat > /etc/unbound/conf.d/killdeer-dns64.conf <<EOF
server:
  interface: <prefix>::1
  interface: 127.0.0.1
  ip-freebind: yes
  access-control: <prefix>::/64 allow
  module-config: "dns64 validator iterator"
  dns64-prefix: 64:ff9b::/96
  dns64-synthall: yes
  prefer-ip4: yes
EOF
unbound-checkconf && systemctl enable --now unbound
```

Until it runs, those members have no DNS.

### Outbound mail

Outbound TCP port 25 is blocked by default on the public side of every VM.
Mail that a member sends through a gateway leaves from the gateway VM's
public interface, so it is blocked there too. Send through a mail provider
on port 587 or 465, which are never blocked. Port 25 is opened per VM, after
review: when members send through a gateway, it is the **gateway VM** that
needs the approval, not the members. Email support with that VM's name and
what it sends.

## DNS

Killdeer runs no DNS service for private networks.

- Members' names are not published anywhere. Use addresses, `/etc/hosts`, or
  a resolver of your own on one of your VMs.
- A VM with a public address keeps the resolvers it already has.
- A private-only VM on a network with no gateway is given no resolvers.
- A private-only VM on a network with a gateway is given public resolvers
  that it reaches through the gateway; the
  [table above](#address-families-default-routes-and-resolvers) lists them.
  They work only once the gateway forwards traffic.
- To use other resolvers, set them in the guest.

## Linking two networks

A VM can join several networks, with a separate private interface in each.
There are two ways to link two networks through one VM:

- **Routed link.** Attach the VM as gateway of both networks and enable
  forwarding in it. Traffic keeps its original source addresses. Attaching
  and forwarding are not enough on their own; see
  [Making a routed link work](#making-a-routed-link-work).
- **Port-forwarding link.** Attach the VM as an ordinary member of both.
  Clients connect to the VM's own address in their network; the VM forwards
  the port to the other network (DNAT) and masquerades the connection. No
  routes are needed on the members.

An ordinary member may only send from its own address in each network.
Plain forwarding through an ordinary member, or masquerade alone with static
routes on the members, therefore does not work: replies would carry the
other network's addresses and are dropped.

### Making a routed link work

Two more things are needed, in the examples for networks `10.0.0.0/24` and
`10.0.1.0/24`.

**Allow the traffic in the gateway's firewall.** The firewall the setup
scripts install forwards new connections only to destinations outside the
gateway's private ranges, so it drops everything between the two networks.
Add an allowance for each direction, and for each family the networks share,
in a file of your own, then reload:

```sh
cat > /etc/nftables/killdeer-gateway.d/local-link.nft <<'EOF'
add rule inet killdeer_gateway forward ip saddr 10.0.0.0/24 ip daddr 10.0.1.0/24 accept
add rule inet killdeer_gateway forward ip saddr 10.0.1.0/24 ip daddr 10.0.0.0/24 accept
EOF
nft -f /etc/nftables/killdeer-gateway.nft
```

Narrow the rules to the ports and hosts you need. The generated NAT rules
leave traffic between private ranges untranslated, so no NAT change is
needed. With a firewall of your own, allow forwarding between the two ranges
in it instead.

**Make every member route the other network to the gateway.** A member
reaches the other network through the gateway only if a route says so, and
replies need the same on the other side:

- A private-only member whose default route for that family is the gateway
  needs nothing. The
  [table above](#address-families-default-routes-and-resolvers) shows when
  it gets one.
- A member with a public address keeps its public default route, so it would
  send the other network's range to the Internet. Add a route in the guest,
  for example `ip route add 10.0.1.0/24 via 10.0.0.1` on a member of
  `10.0.0.0/24`.
- A private-only member that gets no default route for the family (for
  example on an IPv4 network whose gateway has public IPv6 only) needs the
  same explicit route.

`ip route add` lasts until the next reboot; make the route permanent in the
guest's own network configuration. The gateway VM itself needs no route: it
is directly connected to both networks.

## Checking connectivity

From your account:

```text
network show backend
```

Each member line ends in `(ready)` once the change has been applied, or
`(applying changes)` while it is in progress. Start a VM after its line says
ready.

Inside a member (addresses are examples):

```sh
ip -br addr                        # the private interface is UP with its address
ping -c 3 10.0.0.10                # another member
ping -c 3 -M do -s 1472 10.0.0.10  # full-size packets on an MTU 1500 network
                                   # (Alpine's ping has no -M: use -s 1472 alone)
ping -c 3 10.0.0.1                 # the gateway, if the network has one
```

On an MTU 1380 network use `-s 1352`. For IPv6 use the members' `fd…`
addresses.

Inside a private-only member behind a gateway:

```sh
ip route show default              # default via 10.0.0.1
ping -c 3 1.1.1.1                  # the gateway forwards and translates
getent hosts example.com           # the resolvers answer
```

If the first ping between members fails, check in this order: both VMs were
started after attaching; the interface with the profile's MAC address is up
and has the address `network show` lists; the guest's own firewall allows
the traffic.

## Detaching, deleting and cleaning up

```text
stop web
network detach backend web
stop router
network detach backend router
delete database --confirm
network delete backend --confirm
```

- Stop a VM and wait for it to stop before detaching. Detaching removes the
  virtual interface at the VM's next start and changes nothing inside the
  VM: remove the profile or connection you installed yourself.
- Detaching the gateway VM clears the network's gateway. To move the gateway
  to another VM, detach the old one, wait until `network show` reports the
  members ready, then attach the replacement with `--gateway`. Existing
  members keep their guest configuration through a gateway change; check
  `network profile` for what applies now.
- A private-only VM must keep the network it was created in. Delete the VM
  to remove it from that network. Networks it was attached to later can be
  detached.
- Deleting a VM removes it from all its networks automatically.
- `network delete` needs `--confirm` and an empty network; otherwise it
  lists the VMs still attached. Deleting a network frees its range and its
  place in your network limit.
- Wait for one change to be applied before making the next on the same
  network. If a command reports that the result is uncertain, run
  `network show backend` before retrying.

To remove everything from the quick start: `delete database --confirm`,
`stop web`, `network detach backend web`, `network delete backend --confirm`.

## Addresses of VMs that leave

A VM gets the lowest address its network has never given out; released
addresses are used only once none of those are left. When a VM is
detached or deleted, its address rests: it is not given to another VM until
the old interface has been removed everywhere and a further **25 hours**
have passed. So if you detach a VM and attach it again soon afterwards, it
gets a **different address**. Use the address `network show` prints, not the
one you remember.

The wait is longer than a DHCP lease (24 hours) and than the neighbour
caches guests keep by default, so machines on the network no longer remember
the address as belonging to the old VM. A static neighbour entry or other
fixed MAC binding you configured yourself is not cleared by waiting; remove
it when you remove the VM. The wait cannot be shortened.

An address that comes back is given to a new interface with a new MAC
address. Within a network a MAC address is never used twice. Only when every
address has been used once does the network start giving out rested ones
that have finished their wait, the longest-rested first. A dual-stack VM that reuses an IPv4 address also gets the IPv6 address
that went with it, when that one is free as well.

If all 245 member addresses of a `/24` are attached or resting,
`network attach` and `create --network` refuse. When the time an address
comes back is known, the message gives it, for example:

```text
network 'backend' has no free IPv4 address right now: every address has been
used. 3 addresses are cooling down after the VM that held them left; the next
becomes available at 2026-12-10 03:43 UTC (in about 7 hours)
```

The time is known only once the old interface's removal has been confirmed.
Until then the message says instead that addresses are still being cleaned
up after the VM left (retry after `network show` reports the members ready),
or that addresses of VMs that left cannot be given out again yet (try again
later or contact support). If every address is attached to a VM, it tells
you to detach or delete one.

Once every address has been used and some are resting, `network show` prints
an `Addresses:` line with the number resting, and the time the next one can
be given out again when that time is known.

## Limits

| Limit | Value |
| --- | --- |
| Networks per account | 5 by default |
| Attached VMs per network | 128 |
| Private interfaces per account, all networks together | 400 |
| Networks per VM | 8 |
| Gateways per network | 1 |
| IPv4 range per network | one `/24` |
| Gateway size | standard or larger |

The number of networks per account is a platform setting and may differ from
the default; `network create` names your limit when you reach it. These
count what exists now. Deleting a network or detaching a VM gives its
place back; nothing counts how many you have ever made. Private-only VMs
also count toward your account's VM limit (`billing limits`).

While this is a beta the platform as a whole also has ceilings, on networks
and on private interfaces. If one is reached, `network create`,
`network attach` or `create --network` answers that the beta is at capacity;
existing networks keep working. Try again later or contact support.

## What cannot be changed

- **A network:** its family, ranges, MTU and DHCP setting. Create a new
  network instead.
- **Addresses:** you cannot choose or change a member's address.
- **A private-only VM:** its size, its disk and its private-only status are
  fixed when it is created. `resize`, `resize-disk`, `add-ipv4` and
  `add-ipv6` are always refused, and it cannot leave the network it was
  created in, so detaching does not help. Create a new VM instead.
- **The size and disk of a public VM while it is attached to any network:**
  `resize` and `resize-disk` are refused. Stop the VM, detach it from all
  its networks, make the change, and attach it again; it gets a different
  private address. A password reset and regenerating the VM's first-boot
  configuration are also refused while it is attached.
- **A VM's public address families:** choose them when you create the VM.
  `add-ipv4` and `add-ipv6` are refused on a VM attached to a network, and
  detaching does not change that: a VM that can attach has routed addresses,
  and a routed VM's address families are fixed at creation. Create a new
  dual-stack VM instead.
- **Membership:** attach and detach need the VM stopped. A running VM's
  interfaces are never changed.
- **Moving between hosts:** a VM with a private interface cannot be
  live-migrated to another host.
- **Private-only VMs on Void:** not available yet.

## Billing

- **Private networking is free during the beta.** There is no charge for a
  network, a private address, a private interface or private traffic.
- **A private-only VM** pays for its compute and boot disk like any VM, and
  nothing for addresses, because it has none that are public. With the
  default 10 GB disk the monthly base fee is $1 instead of the $2 of a VM
  with public IPv4, plus the hourly runtime price of its size while it is
  powered on. A Micro that runs all month comes to about $5. `sizes` prints
  current prices.
- **A public VM** attached to a network, including a gateway, pays exactly
  what it paid before: its base fee (boot disk, and public IPv4 if it has
  one) and its runtime.
- **While a VM is stopped** it pays no runtime. Its monthly base fee
  continues, as for any stopped VM. A stopped private-only VM therefore
  costs its disk only.
- Runtime budgets and account limits apply to private-only VMs as to any
  other VM.

## The interactive console

Run `ssh -p 2222 you@killdeer.plover.digital` with no command for the
preview of the new interactive console (the menu on the default port has no
network screens).
Its **Networks** tab does what the `network` commands do:

| Key | Action |
| --- | --- |
| `n` | Create a network |
| `a` | Attach a stopped VM to the selected network |
| `x` | Detach a VM |
| `G` | Set or clear the gateway; a selection screen asks for the setup |
| `r` | Show the gateway setup steps again |
| `d` | Delete the selected network |

On the network step of the new-VM screens your private networks are listed
below the public options. Press `p` to move to that list and Space to tick a
network (`g` asks for the gateway role). "Private only" appears among the
public options only after at least one private network is ticked. As on the
command line, nothing is changed inside
a VM: the console shows the `network profile` and `network gateway-setup`
commands to run. A public VM created with a network ticked is in the same
position as one attached later: on images that do not bring the interface up
by themselves, apply its profile. A gateway chosen here gets the role only;
run `network gateway-setup` for the setup you want.

## Troubleshooting

| Message or symptom | What to do |
| --- | --- |
| `Private networking is not available on your account yet.` | The beta is not open to your account. |
| `verify your account before creating a private network` | Finish account verification, as for creating a VM. |
| `VM '…' must be stopped` | Run `stop <vm>`, wait until `status <vm>` shows it stopped, and retry. |
| `VM '…' has an operation in progress; wait for it to finish before retrying` | The VM only just stopped or changed. Wait a few seconds and retry. |
| `network '…' is applying changes` | A previous change is still being applied. Run `network show <network>` and retry when the members are ready. |
| `the result is uncertain` | Run `network show <network>` to see whether the change happened before retrying. |
| `attach requires routed public /32 or /128 addresses; delegated IPv6 prefixes cannot attach` | The VM has an on-link address or a delegated prefix. Use a VM created with a routed `/32` and/or `/128`. |
| `a gateway requires a stopped public VM with routed addresses, size standard or larger…` | Check each condition; a private-only VM cannot be a gateway, and the network must not have one already. |
| `start VM '…' once to finish its requested guest configuration` | A password reset or regeneration is pending. Start the VM once, stop it, then attach. |
| `CIDR overlaps network '…'` | Choose another `/24`, or omit `--cidr`. |
| `no free IPv4 address right now` | All 245 addresses are attached or resting. The message says when one is free if that is known; see [Addresses of VMs that leave](#addresses-of-vms-that-leave). |
| `the private networking beta is at capacity right now` | A platform-wide ceiling was reached; see [Limits](#limits). |
| `a private-only VM cannot be resized` (or grow its disk, or be given a public address) | These are fixed when a private-only VM is created. Create a new VM. |
| `a VM attached to a private network cannot be resized` (or grow its disk) | Stop it, detach it from all its networks, make the change, attach it again. |
| `a VM's public address families are fixed when it is created` | Detaching does not help. Create a new dual-stack VM. |
| `private-only VMs are not supported on this image yet` | Use a current Rocky, Fedora, Ubuntu, Debian, Arch, NixOS or Alpine image (an older revision named explicitly may be refused), or create a public VM and attach it. |
| `gateway setup scripts are available for Rocky, Fedora, Ubuntu and Debian gateways` | [Configure the gateway by hand](#configuring-a-gateway-by-hand). |
| `this gateway's public address family differs from the network's` | See [NAT64 and DNS64](#address-families-default-routes-and-resolvers). |
| The new interface has no address | The image leaves it down, or the network has no `DHCP:` line in `network show`, or it is IPv6: apply `network profile`. Check that the VM was started after attaching. |
| A static profile on Rocky or Fedora has no effect | Run `nmcli connection up <id>` or reboot. |
| Members reach each other but not the Internet | The gateway must be running, have its profile applied and have run a setup script. On the member, check the default route (`ip route`). A member created before the gateway was attached keeps its old configuration: apply its current `network profile`. |
| Names do not resolve on a private-only VM | See [DNS](#dns). The `openrc` and `ip` profiles do not set resolvers; set them yourself. |
| Two networks linked through one gateway cannot reach each other | See [Making a routed link work](#making-a-routed-link-work). |
| Mail on port 25 times out | See [Outbound mail](#outbound-mail). |
| A re-attached VM is unreachable at its old address | It has a new one. See [Addresses of VMs that leave](#addresses-of-vms-that-leave). |

## Support

Email **machines@plover.digital** with your account name, the network name
and the output of `network show <network>`. Do not send private keys or mesh
enrolment keys. Because this is a beta, reports of anything confusing or
wrong in this guide are welcome at the same address.
