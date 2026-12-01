
---
title: m5stack-core2
---


## Constants

```go
const (
	IO0	= GPIO0
	IO1	= GPIO1	// U0TXD
	IO2	= GPIO2
	IO3	= GPIO3	// U0RXD
	IO4	= GPIO4
	IO5	= GPIO5
	IO6	= GPIO6		// SD_CLK
	IO7	= GPIO7		// SD_DATA0
	IO8	= GPIO8		// SD_DATA1
	IO9	= GPIO9		// SD_DATA2
	IO10	= GPIO10	// SD_DATA3
	IO11	= GPIO11	// SD_CMD
	IO12	= GPIO12
	IO13	= GPIO13	// U0RXD
	IO14	= GPIO14	// U1TXD
	IO15	= GPIO15
	IO16	= GPIO16
	IO17	= GPIO17
	IO18	= GPIO18	// SPI0_SCK
	IO19	= GPIO19
	IO21	= GPIO21	// SDA0
	IO22	= GPIO22	// SCL0
	IO23	= GPIO23	// SPI0_SDO
	IO25	= GPIO25
	IO26	= GPIO26
	IO27	= GPIO27
	IO32	= GPIO32	// SDA1
	IO33	= GPIO33	// SCL1
	IO34	= GPIO34
	IO35	= GPIO35	// ADC1
	IO36	= GPIO36	// ADC2
	IO38	= GPIO38	// SPI0_SDI
	IO39	= GPIO39
)
```



```go
const (
	SPI0_SCK_PIN	= IO18
	SPI0_SDO_PIN	= IO23
	SPI0_SDI_PIN	= IO38
	SPI0_CS0_PIN	= IO5

	// LCD (ILI9342C)
	LCD_SCK_PIN	= SPI0_SCK_PIN
	LCD_SDO_PIN	= SPI0_SDO_PIN
	LCD_SDI_PIN	= SPI0_SDI_PIN
	LCD_SS_PIN	= SPI0_CS0_PIN
	LCD_DC_PIN	= IO15

	// SD CARD
	SDCARD_SCK_PIN	= SPI0_SCK_PIN
	SDCARD_SDO_PIN	= SPI0_SDO_PIN
	SDCARD_SDI_PIN	= SPI0_SDI_PIN
	SDCARD_SS_PIN	= IO4
)
```

SPI pins


```go
const (
	// Internal I2C (AXP192 / FT6336U / BM8563 / MPU6886)
	SDA0_PIN	= IO21
	SCL0_PIN	= IO22

	// External I2C (PORT A)
	SDA1_PIN	= IO32
	SCL1_PIN	= IO33

	SDA_PIN	= SDA1_PIN
	SCL_PIN	= SCL1_PIN
)
```

I2C pins


```go
const (
	ADC1	Pin	= IO35
	ADC2	Pin	= IO36
)
```

ADC pins


```go
const (
	DAC1	Pin	= IO25
	DAC2	Pin	= IO26
)
```

DAC pins


```go
const (
	// UART0 (CP2104)
	UART0_TX_PIN	= IO1
	UART0_RX_PIN	= IO3

	UART1_TX_PIN	= IO14
	UART1_RX_PIN	= IO13

	UART_TX_PIN	= UART0_TX_PIN
	UART_RX_PIN	= UART0_RX_PIN
)
```

UART pins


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
	GPIO21	Pin	= 21
	GPIO22	Pin	= 22
	GPIO23	Pin	= 23
	GPIO25	Pin	= 25
	GPIO26	Pin	= 26
	GPIO27	Pin	= 27
	GPIO32	Pin	= 32
	GPIO33	Pin	= 33
	GPIO34	Pin	= 34
	GPIO35	Pin	= 35
	GPIO36	Pin	= 36
	GPIO37	Pin	= 37
	GPIO38	Pin	= 38
	GPIO39	Pin	= 39
)
```

Hardware pin numbers


```go
const (
	PinRising	PinChange	= iota + 1
	PinFalling
	PinToggle
)
```

Pin change interrupt constants for SetInterrupt.


```go
const LEDC_HS_SIG_OUT0_IDX = 71
```

The GPIO matrix can send an internal signal to almost any pin. Each signal has
a number. High-speed LEDC channel 0 is number 71, and the rest follow on from
there, so channels 0 to 7 are 71 to 78.
(From Espressif's soc/gpio_sig_map.h: LEDC_HS_SIG_OUT0_IDX.)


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
	ErrInvalidSPIBus = errors.New("machine: invalid SPI bus")
)
```



```go
var DefaultUART = UART0
```



```go
var (
	UART0	= &_UART0
	_UART0	= UART{
		Bus:		esp.UART0,
		Buffer:		NewRingBuffer(),
		txrxSignal:	14,
		rtsctsSignal:	15,
	}
	UART1	= &_UART1
	_UART1	= UART{
		Bus:		esp.UART1,
		Buffer:		NewRingBuffer(),
		txrxSignal:	17,
		rtsctsSignal:	18,
	}
	UART2	= &_UART2
	_UART2	= UART{
		Bus:		esp.UART2,
		Buffer:		NewRingBuffer(),
		txrxSignal:	198,
		rtsctsSignal:	199,
	}

	uartInterruptConfigured	bool
)
```



```go
var (
	// SPI0 and SPI1 are reserved for use by the caching system etc.
	SPI2	= &SPI{esp.SPI2}
	SPI3	= &SPI{esp.SPI3}
)
```



```go
var (
	ErrInvalidADCPin = errors.New("invalid ADC pin for ESP32")
)
```



```go
var (
	I2C0	= &I2C{Bus: esp.I2C0, funcSCL: 29, funcSDA: 30}
	I2C1	= &I2C{Bus: esp.I2C1, funcSCL: 95, funcSDA: 96}
)
```



```go
var (
	PWM0	= &LEDCPWM{SigOutBase: LEDC_HS_SIG_OUT0_IDX, NumChannels: ledcChannelsESP32, timerNum: 0}
	PWM1	= &LEDCPWM{SigOutBase: LEDC_HS_SIG_OUT0_IDX, NumChannels: ledcChannelsESP32, timerNum: 1}
	PWM2	= &LEDCPWM{SigOutBase: LEDC_HS_SIG_OUT0_IDX, NumChannels: ledcChannelsESP32, timerNum: 2}
	PWM3	= &LEDCPWM{SigOutBase: LEDC_HS_SIG_OUT0_IDX, NumChannels: ledcChannelsESP32, timerNum: 3}
)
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


### func CurrentCore

```go
func CurrentCore() int
```

CurrentCore returns the core number the call was made from.


### func GetRNG

```go
func GetRNG() (uint32, error)
```

GetRNG returns 32 bits from the hardware RNG. The noise source is the radio when it is on, else the SAR ADC.
See ESP32 TRM v5.9 section 18.4 and ESP-IDF bootloader_random_esp32.c.


### func InitADC

```go
func InitADC()
```

InitADC powers up SAR ADC1 and puts it under software control.


### func InitSerial

```go
func InitSerial()
```



### func NewRingBuffer

```go
func NewRingBuffer() *RingBuffer
```

NewRingBuffer returns a new ring buffer.


### func NumCores

```go
func NumCores() int
```

NumCores returns number of cores available on the device.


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

Configure routes the pin to the SAR ADC and sets its attenuation. It returns
an error if the pin has no ADC1 channel. ADCConfig is accepted for API
compatibility but its fields are not used; attenuation is fixed at 11 dB.


### func (ADC) Get

```go
func (a ADC) Get() uint16
```

Get runs a single conversion and returns the result scaled from the 12-bit
hardware value to the full 16-bit range, so values run 0..65520. It returns
0 if the pin has no ADC1 channel.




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
	Bus			*esp.I2C_Type
	funcSCL, funcSDA	uint32
	config			I2CConfig
}
```




### func (*I2C) CheckDevice

```go
func (i2c *I2C) CheckDevice(addr uint16) bool
```

CheckDevice does an empty I2C transaction at the specified address.
This can be used to find out if any device with that address is
connected, e.g. for enumerating all devices on the bus.


### func (*I2C) Configure

```go
func (i2c *I2C) Configure(config I2CConfig) error
```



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

Get returns the current value of a GPIO pin when the pin is configured as an
input or as an output.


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
func (p Pin) SetInterrupt(change PinChange, callback func(Pin)) error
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
	Bus *esp.SPI_Type
}
```

Serial Peripheral Interface on the ESP32.



### func (*SPI) Configure

```go
func (spi *SPI) Configure(config SPIConfig) error
```

Configure and make the SPI peripheral ready to use.


### func (*SPI) Transfer

```go
func (spi *SPI) Transfer(w byte) (byte, error)
```

Transfer writes/reads a single byte using the SPI interface. If you need to
transfer larger amounts of data, Tx will be faster.


### func (*SPI) Tx

```go
func (spi *SPI) Tx(w, r []byte) error
```

Tx handles read/write operation for SPI interface. Since SPI is a synchronous write/read
interface, there must always be the same number of bytes written as bytes read.
This is accomplished by sending zero bits if r is bigger than w or discarding
the incoming data if w is bigger than r.




## type SPIConfig

```go
type SPIConfig struct {
	Frequency	uint32
	SCK		Pin
	SDO		Pin
	SDI		Pin
	LSBFirst	bool
	Mode		uint8
}
```

SPIConfig configures a SPI peripheral on the ESP32. Make sure to set at least
SCK, SDO and SDI (possibly to NoPin if not in use). The default for LSBFirst
(false) and Mode (0) are good for most applications. The frequency defaults
to 1MHz if not set but can be configured up to 40MHz. Possible values are
40MHz and integer divisions from 40MHz such as 20MHz, 13.3MHz, 10MHz, 8MHz,
etc.





## type UART

```go
type UART struct {
	Bus	*esp.UART_Type
	Buffer	*RingBuffer

	txrxSignal		uint32
	rtsctsSignal		uint32
	parityErrorDetected	bool
	dataErrorDetected	bool
	dataOverflowDetected	bool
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





## type WatchdogConfig

```go
type WatchdogConfig = watchdog.Config
```

WatchdogConfig holds configuration for the watchdog timer.

Deprecated: use watchdog.Config from the machine/watchdog package.





