package vn.com.tn20.vpn20

import android.app.AlertDialog
import android.content.res.Configuration
import android.graphics.Color
import android.graphics.drawable.GradientDrawable

/** Match the app's compact cards while retaining Android dialog controls. */
internal fun AlertDialog.vpn20Frame(): AlertDialog = apply {
    val dark = context.resources.configuration.uiMode and Configuration.UI_MODE_NIGHT_MASK == Configuration.UI_MODE_NIGHT_YES
    val density = context.resources.displayMetrics.density
    window?.setBackgroundDrawable(GradientDrawable().apply {
        setColor(Color.parseColor(if (dark) "#1D2421" else "#FFFFFF"))
        cornerRadius = 4 * density
        setStroke(density.toInt().coerceAtLeast(1), Color.parseColor(if (dark) "#343E38" else "#E3E8E5"))
    })
}
