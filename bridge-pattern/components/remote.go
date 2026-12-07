package components

type Device interface {
	TurnOn()
	TurnOff()
}

type Remote struct {
	device Device
}

func (r *Remote) PowerOn() {
	r.device.TurnOn()
}

func (r *Remote) PowerOff() {
	r.device.TurnOff()
}
