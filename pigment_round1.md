# Pigment — Round 1 Tech Screen Notes

## Format (1h)
- Behavioral/situational question in English
- Live code review & refactoring exercise

---

## Behavioral Question

### Structure to follow
- **Overview**: context and your role (1-2 sentences)
- **Key details**: what the situation involved and why it was significant
- **Your contribution**: what you personally did
- **Challenges**: difficulties faced and how you handled them
- **Outcome**: concrete numbers/impact

### Story: Scaleway HV upgrade bot (Ubuntu 18 → 22)

> "At Scaleway as an SRE, The team was responsible for upgrading 3,000+ hypervisors from Ubuntu 18 to 22. Doing it manually one by one with Ansible would have taken months of tedious work. I built an automation bot that each day checked whether several rack of machines were ready for upgrade — meaning its VMs were evacuated — then triggered the Ansible playbook, and at end of day sent a Slack report with results or errors with auto-retry. It ran with a configurable worker pool for parallelism. The main challenge was deployment: HVs only had private network access via bastion, so I deployed the bot on the bastion itself.(APK mirror internal) It ran for several months and fully eliminated our Ubuntu 18 footprint across the fleet. As a follow-up, we also migrated configuration management from Ansible to Salt, so ongoing config updates across the 3k+ HVs no longer required running playbooks machine by machine — Salt master pushed to minions automatically."

### Likely follow-up questions & answers

**"Why the bastion? Were there other options?"**
> "We reused an existing bastion that had been provisioned for AWX but wasn't actively used. It already had private network access to the HVs. From a security standpoint we were actually reducing risk — reusing an existing hardened server avoided provisioning a new entry point into the private network. We kept the bot's footprint minimal and didn't open any new network paths."

**"What happened to the bot after the migration?"**
> "We decommissioned it — the bastion went back to idle, no permanent footprint left."

**"How did you handle failures? What if the bot crashed mid-run?"**
- Be ready to explain: error report sent to Slack with retry, state of which HVs were processed persisted so a restart didn't re-run completed ones

**"How did you know an HV was ready to upgrade?"**
- Be ready to explain the exact check: VMs evacuated off the HV, HV reachable, no active workload

### Key tips
- Lead with one-sentence overview, then go step by step — don't mix all parts
- Always state WHY it mattered (business risk, manual effort cost)
- End with concrete outcome (numbers, time saved, machines affected)
- Mention Salt in one sentence at the end — don't front-load it
- If interviewer finds Salt interesting, they'll ask — then expand

### Story: IPMI security incident (Scaleway baremetal team)

> "At Scaleway on the baremetal team, we had a security incident. IPMI is the protocol used to talk to the BMC — it lets you control the machine out-of-band: reboot it, access the console, reinstall the OS, even when the machine is completely down. We created BMC accounts for users so they could access their machine's virtual console remotely. The problem was the permission level was too wide — users discovered they could also run `ipmitool` commands, including changing the root IPMI password. Once they changed it, we lost our ability to reboot the machine into rescue mode — we were locked out of our own hardware. My role was to identify the root cause and coordinate the fix. We did a postmortem, presented it in the weekly production incident meeting, and shipped two fixes: first, tightening BMC permissions so only root can run IPMI commands — dropping user accounts from Administrator to User/Operator privilege level; second, starting the migration from IPMI to Redfish, which has proper RBAC and finer-grained permission control. The short-term fix was deployed quickly, the Redfish migration was a longer-term initiative."

### Likely follow-up questions & answers

**"Could you not just fix it in IPMI?"**
> "Yes — IPMI has privilege levels (User, Operator, Administrator). Dropping users from Administrator to Operator prevents them from changing passwords. But IPMI's model is coarse — just 5 levels, no fine-grained control over specific commands. Redfish is the right long-term answer: proper RBAC, deny specific endpoints, much more flexible."

**"How did you detect it in the first place?"**
> "We discovered it when a client released their machine — stopped paying for it. The cleanup process couldn't complete because we lost control of the machine: we couldn't power cycle it via IPMI since the root credentials had been changed. The machine was stuck in a cleaning state, blocking that hardware from being reallocated."

**"How many machines were affected?"**
> "Over 100 machines had their root IPMI credentials changed — all stuck in an uncontrollable state, hardware blocked from reallocation."

### Story: DHCP relay disagreement (Scaleway provisioning project)

> "On the server provisioning project at Scaleway, we implemented a DHCP server with DHCP relay to assign IPs across subnets. The relay wasn't working, and my colleague believed the issue was on the relay side — that our implementation wasn't handling the packet correctly. Rather than argue, I used tcpdump and dhcpdump to inspect the full DHCP packets and reproduced the setup in a local virtual environment using an open-source DHCP server — it worked fine. That ruled out the relay. I then dug into the DHCP server code and found it wasn't implementing a specific relay agent information option defined in the RFC. I brought the RFC as evidence, we aligned on the root cause, and patched the DHCP server to implement the missing option."

### Likely follow-up questions & answers

**"How did you handle the disagreement with your colleague?"**
> "I didn't argue back directly — I went and built proof. I reproduced it locally, used tcpdump/dhcpdump to inspect the packets at every step, and let the data speak. Once I had the RFC pointing to the exact missing option, there was nothing left to disagree about."

**"Why tcpdump/dhcpdump specifically?"**
> "DHCP issues are hard to debug at the application level — the protocol is UDP-based and stateful across multiple packets (discover, offer, request, ack). tcpdump captures the raw packets, dhcpdump parses them into human-readable DHCP fields so you can see exactly which options are present or missing in each packet."

### Story: Cloudinit metadata endpoint (Scaleway baremetal — end to end ownership)

> "At Scaleway I owned the baremetal cloudinit metadata endpoint end to end. Cloud-init lets you configure a machine at first boot — hostname, SSH keys, network config. The compute team already had their endpoint exposed and upstreamed into canonical cloud-init. My goal was to do the same for baremetal, staying as compatible as possible so clients could reuse the same configs across VMs and baremetal — and have a single unified documentation. The hard part was network design. Compute uses a loopback IP — the VM calls it, an LB on the hypervisor intercepts and proxies to a private endpoint. For baremetal there's no hypervisor layer, so replicating that would mean configuring LBs at the rack switch level — not all switches supported it, and it would require rack-by-rack rollout. After meetings with the hardware, compute, and product teams, we decided on a pragmatic approach: fork the upstream cloud-init repo, keep it synced, and expose a public endpoint with basic auth — the credentials are tied to the machine ID so only that machine can access its own metadata. The endpoint is GET only — machines read their config at boot, clients define the config separately through Scaleway's existing IAM and API key system. It was shipped for a subset of distributions before I left — the foundation was in place and the rollout was ongoing."

### Likely follow-up questions & answers

**"Why basic auth and not mTLS?"**
> "The endpoint is read-only and the credentials are tied to the machine ID — only that machine knows its credentials. We're verifying machine identity from the server side, not doing mutual auth. mTLS would add complexity without meaningful security benefit here."

**"Why fork upstream instead of contributing back?"**
> "We needed to move fast and the baremetal-specific changes were Scaleway-specific — not general enough to upstream immediately. Forking let us ship and keep the repo synced with upstream in parallel. Contributing back was a longer-term goal."

**"Was it fully shipped?"**
> "For a subset of distributions before I left — the foundation was in place and the rollout was ongoing across more distributions."

---

## Code Review & Refactoring Exercise

### What they assess
- Can you READ unfamiliar code?
- Do you give constructive, structured feedback out loud?
- Is your thinking process clear?

### How to approach it
1. Read the code first — don't jump to fixing
2. Narrate what you see: *"this uses `%v` here, which breaks error unwrapping"*
3. Prioritize: critical bugs first, style last
4. Propose the fix and explain the tradeoff

### Common anti-patterns to spot
| Anti-pattern | Why it matters |
|---|---|
| `%v` instead of `%w` in `fmt.Errorf` | breaks `errors.Is`/`errors.As` chain |
| Raw `go` without WaitGroup/channel | goroutine leak |
| Missing `defer cancel()` after `WithTimeout` | context leak |
| `context.Background()` deep in stack | parent cancellation ignored |
| No DB connection pool config | unbounded connections under load |
| `sync.Mutex` where `sync.RWMutex` fits | unnecessary write lock on reads |
| Magic numbers / hardcoded config | not injectable, not testable |
