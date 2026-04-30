package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /robots/v0/jobs */
public suspend fun JobsApi.listJobs(
    workflow: ListJobs_Param_Workflow?,
    status: Any?,
    assetId: String?,
    limit: Int?,
    page: Int?
): ListJobsResponse {
    return this.listJobs(workflow = workflow, status = status, assetId = assetId, limit = limit, page = page, options = RequestOptions())
}

/** GET /robots/v0/jobs */
public suspend fun JobsApi.listJobsWithResponse(
    workflow: ListJobs_Param_Workflow?,
    status: Any?,
    assetId: String?,
    limit: Int?,
    page: Int?
): Pair<ListJobsResponse, Response> {
    return this.listJobsWithResponse(workflow = workflow, status = status, assetId = assetId, limit = limit, page = page, options = RequestOptions())
}

/** POST /robots/v0/jobs/{JOB_ID}/cancel */
public suspend fun JobsApi.cancelJob(
    JOBID: String
): CancelJobResponse {
    return this.cancelJob(JOBID = JOBID, options = RequestOptions())
}

/** POST /robots/v0/jobs/{JOB_ID}/cancel */
public suspend fun JobsApi.cancelJobWithResponse(
    JOBID: String
): Pair<CancelJobResponse, Response> {
    return this.cancelJobWithResponse(JOBID = JOBID, options = RequestOptions())
}
