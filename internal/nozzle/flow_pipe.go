package nozzle

type flowPipe struct {
	open bool
	tags map[int]float64
}

func newFlowPipe() *flowPipe {
	return &flowPipe{open: true, tags: make(map[int]float64, 4)}
}

func (p *flowPipe) Close() {
	p.open = false
	p.tags = nil
}

func (p *flowPipe) tag(i int, v float64) {
	p.tags[i] = v
}

func sealFlowPipe(v float64) {
	p := newFlowPipe()
	p.Close()
	p.tag(0, v)
}
