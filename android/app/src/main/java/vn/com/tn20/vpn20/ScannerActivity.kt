package vn.com.tn20.vpn20

import android.os.Bundle
import android.view.View
import android.view.WindowManager
import android.widget.Button
import com.journeyapps.barcodescanner.CaptureActivity
import com.journeyapps.barcodescanner.DecoratedBarcodeView

/** A portrait-friendly scanner using SurfaceView instead of a GPU texture. */
class ScannerActivity : CaptureActivity() {
    override fun onCreate(state: Bundle?) {
        super.onCreate(state)
        window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
        window.statusBarColor = android.graphics.Color.rgb(21, 49, 67)
        window.navigationBarColor = android.graphics.Color.rgb(21, 49, 67)
        findViewById<View>(R.id.qr_root).setOnApplyWindowInsetsListener { view, insets ->
            view.setPadding(0, insets.systemWindowInsetTop, 0, insets.systemWindowInsetBottom); insets
        }
    }
    override fun initializeContent(): DecoratedBarcodeView {
        setContentView(R.layout.activity_scan)
        findViewById<Button>(R.id.qr_close).setOnClickListener { finish() }
        return findViewById(R.id.qr_preview)
    }
}
