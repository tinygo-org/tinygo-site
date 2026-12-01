
---
title: m5stamp-c3
---


## Constants

```go
const (
	IO0	= GPIO0
	IO1	= GPIO1
	IO2	= GPIO2
	IO3	= GPIO3
	IO4	= GPIO4
	IO5	= GPIO5
	IO6	= GPIO6
	IO7	= GPIO7
	IO8	= GPIO8
	IO9	= GPIO9
	IO10	= GPIO10
	IO11	= GPIO11
	IO12	= GPIO12
	IO13	= GPIO13
	IO14	= GPIO14
	IO15	= GPIO15
	IO16	= GPIO16
	IO17	= GPIO17
	IO18	= GPIO18
	IO19	= GPIO19
	IO20	= GPIO20
	IO21	= GPIO21

	XTAL_32K_P	= IO0
	XTAL_32K_N	= IO1
	MTMS		= IO4
	MTDI		= IO5
	MTCK		= IO6
	MTDO		= IO7
	VDD_SPI		= IO11
	SPIHD		= IO12
	SPISP		= IO13
	SPICS0		= IO14
	SPICLK		= IO15
	SPID		= IO16
	SPIQ		= IO17
	U0RXD		= IO20
	U0TXD		= IO21

	UART0_TX_PIN	= U0TXD
	UART0_RX_PIN	= U0RXD
	UART_TX_PIN	= UART0_TX_PIN
	UART_RX_PIN	= UART0_RX_PIN
)
```



```go
const (
	A0	= IO0
	A1	= IO1
	A2	= IO2
	A3	= IO3
	A4	= IO4
	A5	= IO5
)
```

Analog pins


```go
const (
	SDA_PIN	= IO8
	SCL_PIN	= IO9
)
```

I2C pins. See arduino-esp32 variants/m5stack_stamp_c3/pins_arduino.h.


```go
const (
	SPI_SCK_PIN	= IO4
	SPI_SDO_PIN	= IO6
	SPI_SDI_PIN	= IO5
)
```

SPI pins. See arduino-esp32 variants/m5stack_stamp_c3/pins_arduino.h.


```go
const (
	WS2812 = IO2
)
```



```go
const (
	TWI_FREQ_100KHZ	= 100000
	TWI_FREQ_400KHZ	= 400000
)
```

TWI_FREQ is the I2C bus speed. Normally either 100 kHz, or 400 kHz for high-speed bus.

Deprecated: use 100 * machine.KHz or 400 * machine.KHz instead.


```go
const (
	// I2CReceive indicates target has received a message from the controller.
	I2CReceive	I2CTargetEvent	= iota

	// I2CRequest indicates the controller is expecting a message from the target.
	I2CRequest

	// I2CFinish indicates the controller has ended the transaction.
	//
	// I2C controllers can chain multiple receive/request messages without
	// relinquishing the bus by doing 'restarts'.  I2CFinish indicates the
	// bus has been relinquished by an I2C 'stop'.
	I2CFinish
)
```



```go
const (
	// I2CModeController represents an I2C peripheral in controller mode.
	I2CModeController	I2CMode	= iota

	// I2CModeTarget represents an I2C peripheral in target mode.
	I2CModeTarget
)
```



```go
const (
	I2SModeSource	I2SMode	= iota
	I2SModeReceiver
	I2SModePDM
	I2SModeSourceReceiver
)
```



```go
const (
	I2StandardPhilips	I2SStandard	= iota
	I2SStandardMSB
	I2SStandardLSB
)
```



```go
const (
	I2SClockSourceInternal	I2SClockSource	= iota
	I2SClockSourceExternal
)
```



```go
const (
	I2SDataFormatDefault	I2SDataFormat	= 0
	I2SDataFormat8bit			= 8
	I2SDataFormat16bit			= 16
	I2SDataFormat24bit			= 24
	I2SDataFormat32bit			= 32
)
```



```go
const Device = deviceName
```

Device is the running program's chip name, such as "ATSAMD51J19A" or
"nrf52840". It is not the same as the CPU name.

The constant is some hardcoded default value if the program does not target a
particular chip but instead runs in WebAssembly for example.


```go
const (
	KHz	= 1000
	MHz	= 1000_000
	GHz	= 1000_000_000
)
```

Generic constants.


```go
const NoPin = Pin(0xff)
```

NoPin explicitly indicates "not a pin". Use this pin if you want to leave one
of the pins in a peripheral unconfigured (if supported by the hardware).


```go
const (
	PinOutput	PinMode	= iota
	PinInput
	PinInputPullup
	PinInputPulldown
	PinAnalog
)
```



```go
const (
	GPIO0	Pin	= 0
	GPIO1	Pin	= 1
	GPIO2	Pin	= 2
	GPIO3	Pin	= 3
	GPIO4	Pin	= 4
	GPIO5	Pin	= 5
	GPIO6	Pin	= 6
)
```



```go
const (
	ADC0	Pin	= GPIO0
	ADC1	Pin	= GPIO1
	ADC2	Pin	= GPIO2
	ADC3	Pin	= GPIO3
	ADC4	Pin	= GPIO4
	ADC5	Pin	= GPIO5	// avoid when WiFi is used.
)
```



```go
const (
	GPIO7	Pin	= 7
	GPIO8	Pin	= 8
	GPIO9	Pin	= 9
	GPIO10	Pin	= 10
	GPIO11	Pin	= 11
	GPIO12	Pin	= 12
	GPIO13	Pin	= 13
	GPIO14	Pin	= 14
	GPIO15	Pin	= 15
	GPIO16	Pin	= 16
	GPIO17	Pin	= 17
	GPIO18	Pin	= 18
	GPIO19	Pin	= 19
	GPIO20	Pin	= 20
	GPIO21	Pin	= 21
)
```



```go
const (
	PinRising	PinChange	= iota + 1
	PinFalling
	PinToggle
)
```

Pin change interrupt constants for SetInterrupt.


```go
const (
	FSPICLK_IN_IDX	= uint32(63)
	FSPICLK_OUT_IDX	= uint32(63)
	FSPIQ_IN_IDX	= uint32(64)
	FSPIQ_OUT_IDX	= uint32(64)
	FSPID_IN_IDX	= uint32(65)
	FSPID_OUT_IDX	= uint32(65)
	FSPIHD_IN_IDX	= uint32(66)
	FSPIHD_OUT_IDX	= uint32(66)
	FSPIWP_IN_IDX	= uint32(67)
	FSPIWP_OUT_IDX	= uint32(67)
	FSPICS0_IN_IDX	= uint32(68)
	FSPICS0_OUT_IDX	= uint32(68)
	FSPICS1_OUT_IDX	= uint32(69)
	FSPICS2_OUT_IDX	= uint32(70)
	FSPICS3_OUT_IDX	= uint32(71)
	FSPICS4_OUT_IDX	= uint32(72)
	FSPICS5_OUT_IDX	= uint32(73)
)
```



```go
const (
	I2CEXT0_SCL_OUT_IDX	= 53
	I2CEXT0_SDA_OUT_IDX	= 54
)
```



```go
const (
	LEDC_LS_SIG_OUT0_IDX = 45
)
```

GPIO matrix output signal indices for LEDC (soc/gpio_sig_map.h)


```go
const (
	ResetUnknown	ResetCause	= iota
	ResetPowerOn
	ResetSoftware
	ResetWatchdog
	ResetBrownout
	ResetDeepSleep
	ResetDebug
	ResetExternal
	ResetOther
)
```



```go
const (
	Mode0	= 0
	Mode1	= 1
	Mode2	= 2
	Mode3	= 3
)
```

SPI phase and polarity configs CPOL and CPHA


```go
const (
	// ParityNone means to not use any parity checking. This is
	// the most common setting.
	ParityNone	UARTParity	= iota

	// ParityEven means to expect that the total number of 1 bits sent
	// should be an even number.
	ParityEven

	// ParityOdd means to expect that the total number of 1 bits sent
	// should be an odd number.
	ParityOdd
)
```



```go
const WatchdogMaxTimeout = watchdog.MaxTimeout
```

WatchdogMaxTimeout is the maximum watchdog timeout in milliseconds.

Deprecated: use watchdog.MaxTimeout from the machine/watchdog package.





## Variables

```go
var (
	ErrInvalidSampleFrequency = errors.New("i2s: invalid sample frequency")
)
```



```go
var (
	ErrTimeoutRNG		= errors.New("machine: RNG Timeout")
	ErrClockRNG		= errors.New("machine: RNG Clock Error")
	ErrSeedRNG		= errors.New("machine: RNG Seed Error")
	ErrInvalidInputPin	= errors.New("machine: invalid input pin")
	ErrInvalidOutputPin	= errors.New("machine: invalid output pin")
	ErrInvalidClockPin	= errors.New("machine: invalid clock pin")
	ErrInvalidDataPin	= errors.New("machine: invalid data pin")
	ErrNoPinChangeChannel	= errors.New("machine: no channel available for pin interrupt")
)
```



```go
var (
	DefaultUART	= UART0

	UART0	= &_UART0
	_UART0	= UART{Bus: esp.UART0, Buffer: NewRingBuffer()}
	UART1	= &_UART1
	_UART1	= UART{Bus: esp.UART1, Buffer: NewRingBuffer()}

	errSamePins		= errors.New("UART: invalid pin combination")
	errWrongUART		= errors.New("UART: unsupported UARTn")
	errWrongBitSize		= errors.New("UART: invalid data size")
	errWrongStopBitSize	= errors.New("UART: invalid bit size")
)
```



```go
var (
	I2C0 = &I2C{Bus: esp.I2C0}
)
```



```go
var (
	PWM0	= &LEDCPWM{SigOutBase: LEDC_LS_SIG_OUT0_IDX, NumChannels: ledcChannelsC3, timerNum: 0}
	PWM1	= &LEDCPWM{SigOutBase: LEDC_LS_SIG_OUT0_IDX, NumChannels: ledcChannelsC3, timerNum: 1}
	PWM2	= &LEDCPWM{SigOutBase: LEDC_LS_SIG_OUT0_IDX, NumChannels: ledcChannelsC3, timerNum: 2}
	PWM3	= &LEDCPWM{SigOutBase: LEDC_LS_SIG_OUT0_IDX, NumChannels: ledcChannelsC3, timerNum: 3}
)
```



```go
var (
	// SPI0 and SPI1 are reserved for use by the caching system etc.
	SPI2	= &SPI{esp.SPI2}
	SPI0	= SPI2
)
```



```go
var I2S0 = I2S{Bus: esp.I2S0}
```



```go
var (
	ErrInvalidSPIBus	= errors.New("machine: SPI bus is invalid")
	ErrInvalidSPIMode	= errors.New("machine: SPI mode is invalid")
)
```



```go
var (
	_USBCDC	= &USB_DEVICE{
		Bus:	esp.USB_DEVICE,
		Buffer:	NewRingBuffer(),
	}

	USBCDC	Serialer	= _USBCDC
)
```



```go
var USBDev = &USBDevice{}
```



```go
var (
	ErrPWMPeriodTooLong = errors.New("pwm: period too long")
)
```



```go
var Serial = DefaultUART
```

Serial is implemented via the default (usually the first) UART on the chip.


```go
var (
	ErrTxInvalidSliceSize		= errors.New("SPI write and read slices must be same size")
	errSPIInvalidMachineConfig	= errors.New("SPI port was not configured properly by the machine")
)
```



```go
var Watchdog = &watchdogImpl{}
```

Watchdog provides access to the hardware watchdog.

Deprecated: use the machine/watchdog package.





### func AssignCore

```go
func AssignCore(core int)
```

AssignCore assigns the calling goroutine to core until it exits. Without the
cores scheduler only core 0 is valid.

Experimental: this API may change or be removed in a future release.


### func CPUFrequency

```go
func CPUFrequency() uint32
```

CPUFrequency returns the current CPU frequency of the chip.
Currently it is a fixed frequency but it may allow changing in the future.


### func CPUReset

```go
func CPUReset()
```

CPUReset performs a system reset. It resets the CPU and all digital
peripherals, and keeps the RTC domain.


### func ConfigureUSBEndpoint

```go
func ConfigureUSBEndpoint(desc descriptor.Descriptor, epSettings []usb.EndpointConfig, setup []usb.SetupConfig)
```

ConfigureUSBEndpoint, SendZlp and SendUSBInPacket are no-ops. The USB
Serial/JTAG controller does not support programmable USB endpoints.


### func FlashDataEnd

```go
func FlashDataEnd() uintptr
```

Return the end of the writable flash area. Usually this is the address one
past the end of the on-chip flash.


### func FlashDataStart

```go
func FlashDataStart() uintptr
```

Return the start of the writable flash area, aligned on a page boundary. This
is usually just after the program and static data.


### func FlushSerial

```go
func FlushSerial()
```

FlushSerial flushes any pending USB serial TX data. Called from the
runtime (e.g. before sleeping) to ensure data from print() without
a trailing newline gets sent promptly.


### func GetRNG

```go
func GetRNG() (ret uint32, err error)
```

GetRNG returns 32-bit random numbers using the ESP32-C3 true random number generator,
Random numbers are generated based on the thermal noise in the system and the
asynchronous clock mismatch.
For maximum entropy also make sure that the SAR_ADC is enabled.
See esp32-c3_technical_reference_manual_en.pdf p.524


### func InitADC

```go
func InitADC()
```



### func InitSerial

```go
func InitSerial()
```



### func NewRingBuffer

```go
func NewRingBuffer() *RingBuffer
```

NewRingBuffer returns a new ring buffer.


### func ResetReason

```go
func ResetReason() ResetCause
```

ResetReason returns why the chip last reset.

The chip reports power on and chip level brownout with the same code, so
both return ResetPowerOn.


### func ResetReasonRaw

```go
func ResetReasonRaw() uint32
```

ResetReasonRaw returns the chip specific reset code.


### func SendUSBInPacket

```go
func SendUSBInPacket(ep uint32, data []byte) bool
```



### func SendZlp

```go
func SendZlp()
```





## type ADC

```go
type ADC struct {
	Pin Pin
}
```




### func (ADC) Configure

```go
func (a ADC) Configure(config ADCConfig) error
```

ESP32-C3: ADC1 = GPIO0–GPIO4 (ch 0–4), ADC2 = GPIO5 (ch 0). ADC2 shares with Wi‑Fi;
readings may be noisy when Wi‑Fi is active.


### func (ADC) Get

```go
func (a ADC) Get() uint16
```





## type ADCConfig

```go
type ADCConfig struct {
	Reference	uint32	// analog reference voltage (AREF) in millivolts
	Resolution	uint32	// number of bits for a single conversion (e.g., 8, 10, 12)
	Samples		uint32	// number of samples for a single conversion (e.g., 4, 8, 16, 32)
	SampleTime	uint32	// sample time, in microseconds (µs)
}
```

ADCConfig holds ADC configuration parameters. If left unspecified, the zero
value of each parameter will use the peripheral's default settings.





## type BlockDevice

```go
type BlockDevice interface {
	// ReadAt reads the given number of bytes from the block device.
	io.ReaderAt

	// WriteAt writes the given number of bytes to the block device.
	//
	// This interface directly writes data to the underlying block device.
	// Different kinds of devices have different requirements: most can only
	// write data after the page has been erased, and many can only write data
	// with specific alignment (such as 4-byte alignment).
	io.WriterAt

	// Size returns the number of bytes in this block device.
	Size() int64

	// WriteBlockSize returns the block size in which data can be written to
	// memory. It can be used by a client to optimize writes, non-aligned writes
	// should always work correctly.
	WriteBlockSize() int64

	// EraseBlockSize returns the smallest erasable area on this particular chip
	// in bytes. This is used for the block size in EraseBlocks.
	// It must be a power of two, and may be as small as 1. A typical size is 4096.
	EraseBlockSize() int64

	// EraseBlocks erases the given number of blocks. An implementation may
	// transparently coalesce ranges of blocks into larger bundles if the chip
	// supports this. The start and len parameters are in block numbers, use
	// EraseBlockSize to map addresses to blocks.
	EraseBlocks(start, len int64) error
}
```

BlockDevice is a raw storage device, such as on-chip flash or a RAM disk.





## type I2C

```go
type I2C struct {
	Bus		*esp.I2C_Type
	txCmdBuf	[8]i2cCommand
}
```




### func (*I2C) Configure

```go
func (i2c *I2C) Configure(config I2CConfig) error
```

Configure configures the I2C bus for use.


### func (*I2C) ReadRegister

```go
func (i2c *I2C) ReadRegister(address uint8, register uint8, data []byte) error
```

ReadRegister transmits the register, restarts the connection as a read
operation, and reads the response.

Many I2C-compatible devices are organized in terms of registers. This method
is a shortcut to easily read such registers. Also, it only works for devices
with 7-bit addresses, which is the vast majority.


### func (*I2C) SetBaudRate

```go
func (i2c *I2C) SetBaudRate(br uint32) error
```



### func (*I2C) Tx

```go
func (i2c *I2C) Tx(addr uint16, w, r []byte) (err error)
```

Tx does a single I2C transaction at the specified address.
It clocks out the given address, writes the bytes in w, reads back len(r)
bytes and stores them in r, and generates a stop condition on the bus.


### func (*I2C) WriteRegister

```go
func (i2c *I2C) WriteRegister(address uint8, register uint8, data []byte) error
```

WriteRegister transmits first the register and then the data to the
peripheral device.

Many I2C-compatible devices are organized in terms of registers. This method
is a shortcut to easily write to such registers. Also, it only works for
devices with 7-bit addresses, which is the vast majority.




## type I2CConfig

```go
type I2CConfig struct {
	Frequency	uint32	// in Hz
	SCL		Pin
	SDA		Pin
}
```

I2CConfig is used to store config info for I2C.





## type I2CMode

```go
type I2CMode int
```

I2CMode determines if an I2C peripheral is in Controller or Target mode.





## type I2CTargetEvent

```go
type I2CTargetEvent uint8
```

I2CTargetEvent reflects events on the I2C bus





## type I2S

```go
type I2S struct {
	Bus	*esp.I2S_Type

	config		I2SConfig
	configured	bool
	running		bool

	tx	i2sRing
	rx	i2sRing
	silence	[]uint32
	scratch	[]uint32
	writing	volatile.Register8

	txDesc	[i2sDescCount]i2sDescriptor
	rxDesc	[i2sDescCount]i2sDescriptor
	txData	[i2sDescCount]bool
	rxData	[i2sDescCount]bool
	txNext	int
	rxNext	int
}
```

I2S on the ESP32-C3, ESP32-C6 and ESP32-S3 (I2S0 only).

Samples are copied into a ring of RAM buffers that GDMA channel 0 plays or
fills in the background, so audio keeps running between calls.



### func (*I2S) Configure

```go
func (i2s *I2S) Configure(config I2SConfig) error
```

Configure sets up the I2S peripheral and starts it.


### func (*I2S) Enable

```go
func (i2s *I2S) Enable(enabled bool)
```

Enable starts or stops the I2S peripheral. Queued samples are dropped.


### func (*I2S) ReadMono

```go
func (i2s *I2S) ReadMono(b []uint16) (int, error)
```

ReadMono reads the left channel. Only 16-bit samples are supported.


### func (*I2S) ReadStereo

```go
func (i2s *I2S) ReadStereo(b []uint32) (int, error)
```

ReadStereo reads frames in the same layout WriteStereo uses.


### func (*I2S) SetSampleFrequency

```go
func (i2s *I2S) SetSampleFrequency(freq uint32) error
```

SetSampleFrequency sets the sample rate.


### func (*I2S) WriteMono

```go
func (i2s *I2S) WriteMono(b []uint16) (int, error)
```

WriteMono plays each sample on both channels. It returns once all samples
are queued. Only 16-bit samples are supported.


### func (*I2S) WriteStereo

```go
func (i2s *I2S) WriteStereo(b []uint32) (int, error)
```

WriteStereo queues stereo frames. At 16-bit each value is one frame with
left in the low half. At 32-bit each value is one sample, left then right.




## type I2SClockSource

```go
type I2SClockSource uint8
```






## type I2SConfig

```go
type I2SConfig struct {
	// clock
	SCK	Pin
	// word select
	WS	Pin
	// data out
	SDO	Pin
	// data in
	SDI		Pin
	Mode		I2SMode
	Standard	I2SStandard
	ClockSource	I2SClockSource
	DataFormat	I2SDataFormat
	AudioFrequency	uint32
	MainClockOutput	bool
	Stereo		bool
}
```

All fields are optional and may not be required or used on a particular platform.





## type I2SDataFormat

```go
type I2SDataFormat uint8
```






## type I2SMode

```go
type I2SMode uint8
```






## type I2SStandard

```go
type I2SStandard uint8
```






## type LEDCPWM

```go
type LEDCPWM struct {
	SigOutBase	uint32	// GPIO matrix signal index for channel 0 (e.g. 73 on S3, 45 on C3)
	NumChannels	uint8
	timerNum	uint8	// 0–3: which LEDC timer (frequency) this PWM uses
	dutyRes		uint8
	configured	bool
}
```




### func (*LEDCPWM) Channel

```go
func (pwm *LEDCPWM) Channel(pin Pin) (uint8, error)
```



### func (*LEDCPWM) Configure

```go
func (pwm *LEDCPWM) Configure(config PWMConfig) error
```



### func (*LEDCPWM) Set

```go
func (pwm *LEDCPWM) Set(channel uint8, value uint32)
```



### func (*LEDCPWM) SetInverting

```go
func (pwm *LEDCPWM) SetInverting(channel uint8, inverting bool)
```

SetInverting inverts the output of a channel.

LEDC has no invert bit. IDLE_LV only sets the pin level when SIG_OUT_EN is 0,
so it cannot invert a running signal. The GPIO matrix does it instead, with
INV_SEL in the FUNCn_OUT_SEL_CFG register of the pin.

Call this after Channel. Pin.configure writes the whole register, so it
clears INV_SEL.


### func (*LEDCPWM) Top

```go
func (pwm *LEDCPWM) Top() uint32
```





## type NullSerial

```go
type NullSerial struct {
}
```

NullSerial is a serial version of /dev/null (or null router): it drops
everything that is written to it.



### func (NullSerial) Buffered

```go
func (ns NullSerial) Buffered() int
```

Buffered returns how many bytes are buffered in the UART. It always returns 0
as there are no bytes to read.


### func (NullSerial) Configure

```go
func (ns NullSerial) Configure(config UARTConfig) error
```

Configure does nothing: the null serial has no configuration.


### func (NullSerial) ReadByte

```go
func (ns NullSerial) ReadByte() (byte, error)
```

ReadByte always returns an error because there aren't any bytes to read.


### func (NullSerial) Write

```go
func (ns NullSerial) Write(p []byte) (n int, err error)
```

Write is a no-op: none of the data is being written and it will not return an
error.


### func (NullSerial) WriteByte

```go
func (ns NullSerial) WriteByte(b byte) error
```

WriteByte is a no-op: the null serial doesn't write bytes.




## type PDMConfig

```go
type PDMConfig struct {
	Stereo	bool
	DIN	Pin
	CLK	Pin
}
```






## type PWMConfig

```go
type PWMConfig struct {
	// PWM period in nanosecond. Leaving this zero will pick a reasonable period
	// value for use with LEDs.
	// If you want to configure a frequency instead of a period, you can use the
	// following formula to calculate a period from a frequency:
	//
	//     period = 1e9 / frequency
	//
	Period uint64
}
```

PWMConfig allows setting some configuration while configuring a PWM
peripheral. A zero PWMConfig is ready to use for simple applications such as
dimming LEDs.





## type Pin

```go
type Pin uint8
```

Pin is a single pin on a chip, which may be connected to other hardware
devices. It can either be used directly as GPIO pin or it can be used in
other peripherals like ADC, I2C, etc.



### func (Pin) Configure

```go
func (p Pin) Configure(config PinConfig)
```

Configure this pin with the given configuration.


### func (Pin) Get

```go
func (p Pin) Get() bool
```

Get returns the current value of a GPIO pin when configured as an input or as
an output.


### func (Pin) High

```go
func (p Pin) High()
```

High sets this GPIO pin to high, assuming it has been configured as an output
pin. It is hardware dependent (and often undefined) what happens if you set a
pin to high that is not configured as an output pin.


### func (Pin) Low

```go
func (p Pin) Low()
```

Low sets this GPIO pin to low, assuming it has been configured as an output
pin. It is hardware dependent (and often undefined) what happens if you set a
pin to low that is not configured as an output pin.


### func (Pin) PortMaskClear

```go
func (p Pin) PortMaskClear() (*uint32, uint32)
```

Return the register and mask to disable a given GPIO pin. This can be used to
implement bit-banged drivers.

Warning: only use this on an output pin!


### func (Pin) PortMaskSet

```go
func (p Pin) PortMaskSet() (*uint32, uint32)
```

Return the register and mask to enable a given GPIO pin. This can be used to
implement bit-banged drivers.

Warning: only use this on an output pin!


### func (Pin) Set

```go
func (p Pin) Set(value bool)
```

Set the pin to high or low.
Warning: only use this on an output pin!


### func (Pin) SetInterrupt

```go
func (p Pin) SetInterrupt(change PinChange, callback func(Pin)) (err error)
```

SetInterrupt sets an interrupt to be executed when a particular pin changes
state. The pin should already be configured as an input, including a pull up
or down if no external pull is provided.

You can pass a nil func to unset the pin change interrupt. If you do so,
the change parameter is ignored and can be set to any value (such as 0).
If the pin is already configured with a callback, you must first unset
this pins interrupt before you can set a new callback.




## type PinChange

```go
type PinChange uint8
```






## type PinConfig

```go
type PinConfig struct {
	Mode PinMode
}
```






## type PinMode

```go
type PinMode uint8
```

PinMode sets the direction and pull mode of the pin. For example, PinOutput
sets the pin as an output and PinInputPullup sets the pin as an input with a
pull-up.





## type ResetCause

```go
type ResetCause uint8
```

ResetCause is why the chip last reset.

Ports that support it provide ResetReason, which returns the cause, and
ResetReasonRaw, which returns the chip specific reset code.



### func (ResetCause) String

```go
func (c ResetCause) String() string
```

String returns a short name for the reset cause.




## type RingBuffer

```go
type RingBuffer struct {
	rxbuffer	[bufferSize]volatile.Register8
	head		volatile.Register8
	tail		volatile.Register8
}
```

RingBuffer is ring buffer implementation inspired by post at
https://www.embeddedrelated.com/showthread/comp.arch.embedded/77084-1.php



### func (*RingBuffer) Clear

```go
func (rb *RingBuffer) Clear()
```

Clear resets the head and tail pointer to zero.


### func (*RingBuffer) Get

```go
func (rb *RingBuffer) Get() (byte, bool)
```

Get returns a byte from the buffer. If the buffer is empty,
the method will return a false as the second value.


### func (*RingBuffer) Put

```go
func (rb *RingBuffer) Put(val byte) bool
```

Put stores a byte in the buffer. If the buffer is already
full, the method will return false.


### func (*RingBuffer) Used

```go
func (rb *RingBuffer) Used() uint8
```

Used returns how many bytes in buffer have been used.




## type SPI

```go
type SPI struct {
	Bus *esp.SPI2_Type
}
```

Serial Peripheral Interface on the ESP32-C3 and ESP32-C6.



### func (*SPI) Configure

```go
func (spi *SPI) Configure(config SPIConfig) error
```

Configure configures the SPI bus for use.


### func (*SPI) Transfer

```go
func (spi *SPI) Transfer(w byte) (byte, error)
```

Transfer writes and reads a single byte.


### func (*SPI) Tx

```go
func (spi *SPI) Tx(w, r []byte) error
```

Tx writes w and reads into r. The shorter slice is padded with zeros or
its extra input is discarded.




## type SPIConfig

```go
type SPIConfig struct {
	Frequency	uint32
	SCK		Pin	// Serial Clock
	SDO		Pin	// Serial Data Out (MOSI)
	SDI		Pin	// Serial Data In  (MISO)
	CS		Pin	// Chip Select (optional)
	LSBFirst	bool	// MSB is default
	Mode		uint8	// Mode0 is default
}
```

SPIConfig is used to store config info for SPI.





## type Serialer

```go
type Serialer interface {
	WriteByte(c byte) error
	Write(data []byte) (n int, err error)
	Configure(config UARTConfig) error
	Buffered() int
	ReadByte() (byte, error)
	DTR() bool
	RTS() bool
}
```






## type UART

```go
type UART struct {
	Bus			*esp.UART_Type
	Buffer			*RingBuffer
	ParityErrorDetected	bool	// set when parity error detected
	DataErrorDetected	bool	// set when data corruption detected
	DataOverflowDetected	bool	// set when data overflow detected in UART FIFO buffer or RingBuffer
	interrupt		interrupt.Interrupt
}
```




### func (*UART) Buffered

```go
func (uart *UART) Buffered() int
```

Buffered returns the number of bytes currently stored in the RX buffer.


### func (*UART) Configure

```go
func (uart *UART) Configure(config UARTConfig) error
```



### func (*UART) Read

```go
func (uart *UART) Read(data []byte) (n int, err error)
```

Read from the RX buffer.


### func (*UART) ReadByte

```go
func (uart *UART) ReadByte() (byte, error)
```

ReadByte reads a single byte from the RX buffer.
If there is no data in the buffer, returns an error.


### func (*UART) Receive

```go
func (uart *UART) Receive(data byte)
```

Receive handles adding data to the UART's data buffer.
Usually called by the IRQ handler for a machine.


### func (*UART) SetBaudRate

```go
func (uart *UART) SetBaudRate(baudRate uint32)
```



### func (*UART) SetFormat

```go
func (uart *UART) SetFormat(dataBits, stopBits int, parity UARTParity) error
```



### func (*UART) Write

```go
func (uart *UART) Write(data []byte) (n int, err error)
```

Write data over the UART's Tx.
This function blocks until the data is finished being sent.


### func (*UART) WriteByte

```go
func (uart *UART) WriteByte(c byte) error
```

WriteByte writes a byte of data over the UART's Tx.
This function blocks until the data is finished being sent.




## type UARTConfig

```go
type UARTConfig struct {
	BaudRate	uint32
	TX		Pin
	RX		Pin
	RTS		Pin
	CTS		Pin
	InvertTX	bool	// Invert TX line (active low becomes active high, etc.)
	InvertRX	bool	// Invert RX line (active low becomes active high, etc.)
}
```

UARTConfig is a struct with which a UART (or similar object) can be
configured. The baud rate is usually respected, but TX and RX may be ignored
depending on the chip and the type of object.





## type UARTParity

```go
type UARTParity uint8
```

UARTParity is the parity setting to be used for UART communication.





## type USBDevice

```go
type USBDevice struct {
	initcomplete		bool
	InitEndpointComplete	bool
}
```

USBDevice is a stub USB device. The USB Serial/JTAG controller only has a
fixed-function CDC-ACM serial port, so the programmable USB device features are no-ops.



### func (*USBDevice) Attach

```go
func (dev *USBDevice) Attach()
```

Attach and Detach are no-ops: the USB Serial/JTAG controller has no
software-controlled soft-connect, it is always attached to the bus.


### func (*USBDevice) ClearStallEPIn

```go
func (dev *USBDevice) ClearStallEPIn(ep uint32)
```



### func (*USBDevice) ClearStallEPOut

```go
func (dev *USBDevice) ClearStallEPOut(ep uint32)
```



### func (*USBDevice) Detach

```go
func (dev *USBDevice) Detach()
```



### func (*USBDevice) SetStallEPIn

```go
func (dev *USBDevice) SetStallEPIn(ep uint32)
```



### func (*USBDevice) SetStallEPOut

```go
func (dev *USBDevice) SetStallEPOut(ep uint32)
```





## type USB_DEVICE

```go
type USB_DEVICE struct {
	Bus		*esp.USB_DEVICE_Type
	Buffer		*RingBuffer
	txPending	bool	// unflushed data in the EP1 TX FIFO
	txStalled	bool	// set when flushAndWait fails (no host reading); cleared when FIFO becomes writable
}
```




### func (*USB_DEVICE) Buffered

```go
func (usbdev *USB_DEVICE) Buffered() int
```

Buffered returns the number of bytes waiting in the receive ring buffer.


### func (*USB_DEVICE) Configure

```go
func (usbdev *USB_DEVICE) Configure(config UARTConfig) error
```

Configure configures the USB Serial/JTAG controller. Only the first call
has an effect.


### func (*USB_DEVICE) DTR

```go
func (usbdev *USB_DEVICE) DTR() bool
```



### func (*USB_DEVICE) RTS

```go
func (usbdev *USB_DEVICE) RTS() bool
```



### func (*USB_DEVICE) ReadByte

```go
func (usbdev *USB_DEVICE) ReadByte() (byte, error)
```

ReadByte returns a byte from the receive ring buffer, or errNoByte when it
is empty.


### func (*USB_DEVICE) Write

```go
func (usbdev *USB_DEVICE) Write(data []byte) (n int, err error)
```



### func (*USB_DEVICE) WriteByte

```go
func (usbdev *USB_DEVICE) WriteByte(c byte) error
```





## type WatchdogConfig

```go
type WatchdogConfig = watchdog.Config
```

WatchdogConfig holds configuration for the watchdog timer.

Deprecated: use watchdog.Config from the machine/watchdog package.





