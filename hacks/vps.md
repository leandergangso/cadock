# VPS

dependencies

```bash
sudo pacman -Syu --needed qemu-full curl openssh cloud-image-utils
sudo usermod -aG kvm "$USER"
newgrp kvm
```
