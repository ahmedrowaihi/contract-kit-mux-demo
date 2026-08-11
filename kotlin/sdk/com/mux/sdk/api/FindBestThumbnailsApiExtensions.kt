package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** POST /robots/v0/jobs/find-best-thumbnails */
public suspend fun FindBestThumbnailsApi.createFindBestThumbnailsJob(
    body: CreateFindBestThumbnailsJobRequest
): FindBestThumbnailsJobResponse {
    return this.createFindBestThumbnailsJob(body = body, options = RequestOptions())
}

/** POST /robots/v0/jobs/find-best-thumbnails */
public suspend fun FindBestThumbnailsApi.createFindBestThumbnailsJobWithResponse(
    body: CreateFindBestThumbnailsJobRequest
): Pair<FindBestThumbnailsJobResponse, Response> {
    return this.createFindBestThumbnailsJobWithResponse(body = body, options = RequestOptions())
}

/** GET /robots/v0/jobs/find-best-thumbnails/{JOB_ID} */
public suspend fun FindBestThumbnailsApi.getFindBestThumbnailsJob(
    JOBID: String
): FindBestThumbnailsJobResponse {
    return this.getFindBestThumbnailsJob(JOBID = JOBID, options = RequestOptions())
}

/** GET /robots/v0/jobs/find-best-thumbnails/{JOB_ID} */
public suspend fun FindBestThumbnailsApi.getFindBestThumbnailsJobWithResponse(
    JOBID: String
): Pair<FindBestThumbnailsJobResponse, Response> {
    return this.getFindBestThumbnailsJobWithResponse(JOBID = JOBID, options = RequestOptions())
}
