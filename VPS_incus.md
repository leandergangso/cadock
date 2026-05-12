# VPS testing

```bash
# init setup
sudo systemctl enable --now incus.service
sudo incus admin init
```

```bash
# start
incus launch images:debian/12 cadock-test --vm
# stop
incus delete cadock-test --force
```
