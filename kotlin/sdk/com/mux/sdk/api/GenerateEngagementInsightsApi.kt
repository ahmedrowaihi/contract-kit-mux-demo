package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface GenerateEngagementInsightsApi {
    /** POST /robots/v0/jobs/generate-engagement-insights */
    suspend fun createGenerateEngagementInsightsJob(
        body: CreateGenerateEngagementInsightsJobRequest,
        options: RequestOptions
    ): GenerateEngagementInsightsJobResponse

    /** POST /robots/v0/jobs/generate-engagement-insights */
    suspend fun createGenerateEngagementInsightsJobWithResponse(
        body: CreateGenerateEngagementInsightsJobRequest,
        options: RequestOptions
    ): Pair<GenerateEngagementInsightsJobResponse, Response>

    /** GET /robots/v0/jobs/generate-engagement-insights/{JOB_ID} */
    suspend fun getGenerateEngagementInsightsJob(
        JOBID: String,
        options: RequestOptions
    ): GenerateEngagementInsightsJobResponse

    /** GET /robots/v0/jobs/generate-engagement-insights/{JOB_ID} */
    suspend fun getGenerateEngagementInsightsJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ): Pair<GenerateEngagementInsightsJobResponse, Response>
}
