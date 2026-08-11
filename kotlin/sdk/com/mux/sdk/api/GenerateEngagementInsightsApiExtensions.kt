package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** POST /robots/v0/jobs/generate-engagement-insights */
public suspend fun GenerateEngagementInsightsApi.createGenerateEngagementInsightsJob(
    body: CreateGenerateEngagementInsightsJobRequest
): GenerateEngagementInsightsJobResponse {
    return this.createGenerateEngagementInsightsJob(body = body, options = RequestOptions())
}

/** POST /robots/v0/jobs/generate-engagement-insights */
public suspend fun GenerateEngagementInsightsApi.createGenerateEngagementInsightsJobWithResponse(
    body: CreateGenerateEngagementInsightsJobRequest
): Pair<GenerateEngagementInsightsJobResponse, Response> {
    return this.createGenerateEngagementInsightsJobWithResponse(body = body, options = RequestOptions())
}

/** GET /robots/v0/jobs/generate-engagement-insights/{JOB_ID} */
public suspend fun GenerateEngagementInsightsApi.getGenerateEngagementInsightsJob(
    JOBID: String
): GenerateEngagementInsightsJobResponse {
    return this.getGenerateEngagementInsightsJob(JOBID = JOBID, options = RequestOptions())
}

/** GET /robots/v0/jobs/generate-engagement-insights/{JOB_ID} */
public suspend fun GenerateEngagementInsightsApi.getGenerateEngagementInsightsJobWithResponse(
    JOBID: String
): Pair<GenerateEngagementInsightsJobResponse, Response> {
    return this.getGenerateEngagementInsightsJobWithResponse(JOBID = JOBID, options = RequestOptions())
}
