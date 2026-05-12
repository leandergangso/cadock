# VPS testing

```bash
# start VM
multipass launch 24.04 --name cadock-test --cpus 2 --memory 2G --disk 20G
multipass info cadock-test
multipass shell cadock-test

# run within multipass shell
mkdir -p ~/.ssh
echo '<your-public-key>' >> ~/.ssh/authorized_keys
chmod 700 ~/.ssh
chmod 600 ~/.ssh/authorized_keys

# run from host
ssh ubuntu@[vm-ip]

# test against VM
cadock bootstrap deploy --host
# or
cadock bootstrap vps ubuntu@[vm-ip]
```

```bash
# reset to clean VPS state
multipass delete cadock-test --purge
multipass launch 24.04 --name cadock-test --cpus 2 --memory 2G --disk 20G
```

```bash
#!/usr/bin/env bash
set -euo pipefail

multipass delete cadock-test --purge >/dev/null 2>&1 || true
multipass launch 24.04 --name cadock-test --cpus 2 --memory 2G --disk 20G

IP="$(multipass info cadock-test | awk '/IPv4/ { print $2; exit }')"

multipass exec cadock-test -- bash -lc "
mkdir -p ~/.ssh
echo '$(cat ~/.ssh/id_ed25519.pub)' >> ~/.ssh/authorized_keys
chmod 700 ~/.ssh
chmod 600 ~/.ssh/authorized_keys
"

echo "ssh ubuntu@$IP"
```
