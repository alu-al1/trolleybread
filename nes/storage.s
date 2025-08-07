;TODO:alu: mb move all read/write ops to an interrupt

.segment "HEADER"

INES_MAPPER = 0 ; 0 = NROM
INES_MIRROR = 0 ; 0 = horizontal mirroring, 1 = vertical mirroring
INES_SRAM   = 1 ; 1 = battery backed SRAM -- see nes.cfg for addressing

.byte 'N', 'E', 'S', $1A ; ID
.byte $02 ; 16k PRG chunk count
.byte $01 ; 8k CHR chunk count
.byte INES_MIRROR | (INES_SRAM << 1) | ((INES_MAPPER & $f) << 4)
.byte (INES_MAPPER & %11110000)
.byte $0, $0, $0, $0, $0, $0, $0, $0 ; padding

;; utils
ppu_palette_memory = $2007

;; constants
debugger = $0501

.segment "RODATA"
;palette:
;    .byte $0F, $21, $21, $21  ; background palette (green)
;    .byte $0F, $00, $10, $20  ; sprite palette (not used now)
palette_data:
    .byte $0F, $01, $02, $03
    .byte $0F, $06, $16, $26
    .byte $0F, $09, $19, $29
    .byte $0F, $0C, $1C, $2C
    ; sprite palette (second half of $3F00 range)
    .byte $0F, $01, $11, $21
    .byte $0F, $03, $13, $23
    .byte $0F, $05, $15, $25
    .byte $0F, $07, $17, $27
palette_dataz = 32

slot1: .byte $61, $6E, $64, $72, $65, $69, $5F, $70, $6F, $76, $61, $72, $6F, $76, $40, $70, $72, $6F, $74, $6F, $6E, $2E, $6D, $65, $00
slot2: .byte $74, $2E, $6D, $65, $2F, $61, $6C, $75, $5F, $61, $6C, $31, $00
slot3: .byte $70, $69, $67, $65, $6F, $6E, $20, $6D, $61, $69, $6C, $00

.segment "BSS"
state_addr: .res 2
buf_addr: .res 2
cur_addr: .res 2
state: .res 1		; x0 for read and x1 for write; 1x - blocked, 0x - unblocked

_padding: .res 9

storage: .res 128 ;4 slots
storagez = 128
slotz = 32

buf: .res 32    ;;TODO: alu: may be converted to last storage slot
bufz = 32

cursor: .res 1

palette: .res 32
palettez = 32

.segment "ZEROPAGE"	; $0000 to $00FF
;; (mutex | operation | cursor ) & 0b11111
STATE_R         = %10111111  ; just an inversion ~
STATE_W         = %01000000  

STATE_L         = %11111101  ; just an inversion ~
STATE_U         = %00000010

STATE_DONE      = %11111110 ; just an inversion ~
STATE_REQEST    = %00000001
_cmpslot: .res 1

nmi_lock: .res 1
irq_lock: .res 1 ; TODO: concurrensy anyone
frame_count: .res 1


.segment "STARTUP"
.segment "CHARS"

.segment "CODE"
reset:
        
        sei       ; mask interrupts
        lda #0

        sta nmi_lock
                
        sta $2000 ; disable NMI
        sta $2001 ; disable rendering
        sta $4015 ; disable APU sound
        sta $4010 ; disable DMC IRQ
        lda #$40
        sta $4017 ; disable APU IRQ
        cld       ; disable decimal mode
        ldx #$FF
        txs       ; initialize stack
        ; wait for first vblank
        bit $2002               ;bit Z N V
        :
                bit $2002
                bpl :-          ;N is 0
        ; clear all RAM to 0
        lda #0
        ldx #0
        :
                sta $0000, X	; tip: store a into addr with offset X
                sta $0100, X
                sta $0200, X
                sta $0300, X
                sta $0400, X
                sta $0500, X
                sta $0600, X
                sta $0700, X
                sta $6000, X
                inx
                bne :-
        
        
        :       ;; waiting for one vblank
                bit $2002
                bpl :-
	;; NES is initialized, ready to begin!

;@irq_with_no_apu
        cli ;; enabling irq custom interrupt
        lda #%11000000 ; set bit 6 to disable apu
        sta $4017
        
;@preload_assets
;@preload_palette

        ; first comes the black
        ldx #0

        lda #$0F
        sta palette, x
        inx

        ;;https://emulation.gametechwiki.com/index.php/Famicom_color_palette
        lda #$24
        :
                sta palette, x
                inx
                cpx palettez
                bcc :- ; if (x < palettez)
        
        ;; enable NMI + vertical blank NMI for graphical updates
        lda #%10001000
        sta $2000
        sta $2001
;// end @preload_palette     
;// end @preload_assets

        jmp main
        

main:
        jsr fill_storage        ;optimize: make fill_storage a part of main not to be able to jump relatively with @
        
        ;; this is our .so interface =)
        ldx #0
        lda #<state
        sta state_addr, X
        inx
        lda #>state
        sta state_addr, X

        ldx #0
        lda #<buf
        sta buf_addr, X
        inx
        lda #>buf
        sta buf_addr, X

        ldx #0
        lda #<cursor
        sta cur_addr, X
        inx
        lda #>cursor
        sta cur_addr, X

loop:

        ; ;set state by myself now
        ; lda state
        ; ora #(STATE_REQEST | STATE_R)
        ; sta state

        ; lda #$42
        ; sta $6060

         lda state
        sta $6060

        lda state
        and #STATE_REQEST
        beq loop


       

        and #STATE_W
        bne :+

        jsr slot_to_buf
        :       
                jsr buf_to_slot
@unlach:
        lda #0  ;resetting flag
        sta state

@done:
        lda state
        and #STATE_DONE
        sta state


        jmp loop

nmi:
@nmi_enter:
        ; save registers
        pha
        txa
        pha
        tya
        pha
        jmp @nmi_exit
@nmi_try_lock: ;; optimization: mb? lda -> ldx and lda #1 -> inx (TODO: count cycle cost on both) 
        
        
        ;lda nmi_lock
        ;beq :+          ; if (A != 0) JMP
        ;        jmp @nmi_exit

        lda nmi_lock
        bne @nmi_exit

        lda #1
        sta nmi_lock
@nmi_do:
       ;;
        
@palette_to_ppu:
        ;latching PPU and writing palette
        lda $2002       ;reset latch
        
        lda #$3F        
        sta $2006
        lda #0
        sta $2006 

        ldx #0;#palette_dataz - 1  ;TODO: optimize; redundant
        :
                lda palette_data, X
                sta ppu_palette_memory   
                inx;;dex
                cpx #palette_dataz
                bne :- ;bpl

;Background; Tiles from CHR-ROM; Colors
@load_background:
        lda $2002       ; reset PPU address latch
        lda #$20        ; high byte = $2000 (nametable 0)
        sta $2006
        lda #$00
        sta $2006       ; low byte = 0

        ldx #0
        ldy #0

        jmp @nmi_unlock
@fill_nametable:        
        
        lda #1          ; tile index 1 (change as needed)
        sta $2007       ; write to VRAM
        iny
        bne @fill_nametable
        inx
        cpx #4          ; 4×256 = 1024 bytes (full nametable)
        bcc @fill_nametable

@nmi_unlock:
        lda #0
        sta nmi_lock
        
        inc frame_count
        
        jmp @nmi_exit ;TODO: alu: if you are planning to leave @nmi_skip - make it a posjump (e.g :++)

@nmi_skip:
        ;; place for the debugger
@nmi_exit:
        ; restore registers and return
        pla
        tay
        pla
        tax
        pla

        rti

irq:    ; my custom interrupt for working with slots and a cursor
@irq_enter:
        pha
        txa
        pha
        tya
        pha
@irq_try_lock: ;; optimization: mb? lda -> ldx and lda #1 -> inx (TODO: count cycle cost on both) 
        
        lda irq_lock
        bne @irq_try_lock ;; spin lock

        lda #1
        sta irq_lock
@irq_do:
       ;;
        
@irq_unlock:
        lda #0
        sta irq_lock

@irq_exit:
        ; restore registers and return
        pla
        tay
        pla
        tax
        pla

        rti


fill_storage:  ;;this is a subr ;; TODO switch from 'data+padding' to "SZ+data" - just like git does
       
        ; lda #>storage
        ; sta storage
        ; lda #<storage
        ; sta storage+1

;------------slot 1------------------
        ldx #slotz * 0
        ldy #0
slot1_start:
                lda slot1, Y
                sta storage, X
                beq slot1_done
                inx
                iny
                cpy #slotz
                bne slot1_start
slot1_done:
        ;jsr mb_pad_zeroes

;------------slot 2------------------                
        ldx #slotz * 1
        ldy #0
slot2_start:       
                lda slot2, Y
                sta storage, X
                beq slot2_done
                inx
                iny
                cpy #slotz
                bne slot2_start
slot2_done:
        ;jsr mb_pad_zeroes
;------------slot 3------------------   
        ldx #slotz * 2
        ldy #0
slot3_start:       
                lda slot3, Y
                sta storage, X
                beq slot3_done
                inx
                iny
                cpy #slotz
                bne slot3_start
slot3_done:
        ;jsr mb_pad_zeroes
;------------------------------  
        lda #0
        tax
        tay
        
        rts

mb_pad_zeroes:
        :
                lda #$00
                sta storage, X
                inx
                cpy #slotz
                bne :-
        
        rts

calc_cursor:

        lda #0 
        ldx cursor ;<< the cursor value
        beq :++
:        
        clc
        adc #slotz
        dex
        bne :-
        tax
:
        rts

slot_to_buf: ;TODO alu: just store addresses of a and b and use one routine for slot to buf and vice versa
        jsr calc_cursor
        ldy #0
        :
                lda storage, X
                sta buf, Y
                beq :+

                inx
                iny     ;;TODO: cpy on buf size just in case
                
                cpx #slotz
                bne :-
        :
                rts

buf_to_slot:
        jsr calc_cursor
        ldy #0
        :
                lda buf, Y
                sta storage, X
                beq :+

                inx
                iny     ;;TODO: cpy on buf size just in case
                
                cpx #slotz
                bne :-
        :
                rts

.segment "VECTORS"
    .word nmi      ; $FFFA
    .word reset    ; $FFFC
    .word irq      ; $FFFE

; lda #>oam
; > means high byte (most significant byte)
; < means low byte (least significant byte)