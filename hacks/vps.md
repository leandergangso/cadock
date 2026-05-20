# VPS

dependencies

```bash
sudo pacman -Syu --needed qemu-full xorriso curl openssh
sudo usermod -aG kvm "$USER"
newgrp kvm
```
