package vn.com.tn20.vpn20

import android.app.job.JobParameters
import android.app.job.JobService

class UpdateJobService: JobService() {
    private var worker: Thread? = null
    override fun onStartJob(params: JobParameters): Boolean {
        worker=ClientUpdates(applicationContext).checkAsync(false){jobFinished(params,false)}
        return true
    }
    override fun onStopJob(params: JobParameters): Boolean {worker?.interrupt();return true}
}
