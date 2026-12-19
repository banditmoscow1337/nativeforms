package dev.nativeforms.androidkit

import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Paint
import android.text.Layout
import android.text.StaticLayout
import android.text.TextPaint
import java.nio.ByteBuffer
import java.nio.ByteOrder
import kotlin.math.ceil
import kotlin.math.max

/**
 * Native Android text shaper backed by [StaticLayout] and [Bitmap.Config.ALPHA_8].
 *
 * Supports RTL scripts, OpenType ligatures, complex shaping, and fallback fonts.
 * Encodes the result into the compact little-endian NFST binary format decoded by
 * `platform/android/shaper.go` (which caches results in a 4 MiB / 512-entry LRU).
 */
object AndroidTextShaper {
    private const val MAGIC: Int = 0x4E465354 // "NFST"
    private const val HEADER_SIZE = 28
    private const val MAX_MASK_WIDTH = 65536
    private const val MAX_MASK_HEIGHT = 2048
    private const val MAX_MASK_PIXELS = 4L shl 20

    private val paintLock = Any()
    private val textPaint = TextPaint(Paint.ANTI_ALIAS_FLAG or Paint.SUBPIXEL_TEXT_FLAG).apply {
        color = Color.WHITE
    }

    fun shape(text: String, size: Float, scale: Float): ByteArray? {
        if (text.isEmpty() || size <= 0f || size > 512f || scale <= 0f || scale > 8f) {
            return null
        }

        val layout: StaticLayout
        val ascentLogical: Float
        val descentLogical: Float
        synchronized(paintLock) {
            textPaint.textSize = size * scale
            val fm = textPaint.fontMetrics
            ascentLogical = -fm.ascent / scale
            descentLogical = fm.descent / scale
            val desired = ceil(max(Layout.getDesiredWidth(text, textPaint), 1f)).toInt()
            layout = StaticLayout.Builder
                .obtain(text, 0, text.length, textPaint, desired + 4)
                .setAlignment(Layout.Alignment.ALIGN_NORMAL)
                .setIncludePad(false)
                .setMaxLines(1)
                .build()
        }

        if (layout.lineCount <= 0) {
            return null
        }

        val advancePx = max(layout.getLineWidth(0), 0f)
        val advance = advancePx / scale
        if (!advance.isFinite() || advance < 0f) {
            return null
        }

        // Compute logical caret X positions for each Unicode code point boundary
        // (surrogate pairs map to 1 Go rune).
        val runeCount = text.codePointCount(0, text.length)
        val carets = FloatArray(runeCount + 1)
        var runeIdx = 0
        var utf16Idx = 0
        while (utf16Idx < text.length) {
            carets[runeIdx++] = layout.getPrimaryHorizontal(utf16Idx) / scale
            utf16Idx += Character.charCount(text.codePointAt(utf16Idx))
        }
        carets[runeIdx] = layout.getPrimaryHorizontal(text.length) / scale

        val pad = 1
        var maskW = 0
        var maskH = 0
        var alphaBytes: ByteArray? = null
        var offsetX = 0f
        var offsetY = 0f

        if (advancePx > 0f && layout.height > 0) {
            val w = ceil(advancePx).toInt() + pad * 2
            val h = layout.height + pad * 2
            if (w > MAX_MASK_WIDTH || h > MAX_MASK_HEIGHT || w.toLong() * h.toLong() > MAX_MASK_PIXELS) {
                return null
            }
            val bitmap = Bitmap.createBitmap(w, h, Bitmap.Config.ALPHA_8)
            try {
                val canvas = Canvas(bitmap)
                canvas.translate(pad.toFloat(), pad.toFloat())
                layout.draw(canvas)
                val pixels = ByteArray(w * h)
                bitmap.copyPixelsToBuffer(ByteBuffer.wrap(pixels))
                maskW = w
                maskH = h
                alphaBytes = pixels
                offsetX = -pad.toFloat() / scale
                val targetBaseline = (size * 1.2f - ascentLogical - descentLogical) * 0.5f + ascentLogical
                val bitmapBaseline = (layout.getLineBaseline(0) + pad).toFloat() / scale
                offsetY = targetBaseline - bitmapBaseline
            } finally {
                bitmap.recycle()
            }
        }

        val totalSize = HEADER_SIZE + carets.size * 4 + (alphaBytes?.size ?: 0)
        val out = ByteBuffer.allocate(totalSize).order(ByteOrder.LITTLE_ENDIAN)
        out.putInt(MAGIC)
        out.putFloat(advance)
        out.putFloat(offsetX)
        out.putFloat(offsetY)
        out.putInt(carets.size)
        out.putInt(maskW)
        out.putInt(maskH)
        for (c in carets) {
            out.putFloat(c)
        }
        if (alphaBytes != null) {
            out.put(alphaBytes)
        }
        return out.array()
    }
}
