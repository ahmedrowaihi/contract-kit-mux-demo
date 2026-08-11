package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface DirectivesApi {
    /** GET /robots/v0/directives */
    suspend fun listDirectives(
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ): DirectiveListResponse

    /** GET /robots/v0/directives */
    suspend fun listDirectivesWithResponse(
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ): Pair<DirectiveListResponse, Response>

    /** POST /robots/v0/directives */
    suspend fun createDirective(
        body: CreateDirectiveRequest,
        options: RequestOptions
    ): DirectiveResponse

    /** POST /robots/v0/directives */
    suspend fun createDirectiveWithResponse(
        body: CreateDirectiveRequest,
        options: RequestOptions
    ): Pair<DirectiveResponse, Response>

    /** GET /robots/v0/directives/{DIRECTIVE_ID} */
    suspend fun getDirective(
        DIRECTIVEID: String,
        options: RequestOptions
    ): DirectiveResponse

    /** GET /robots/v0/directives/{DIRECTIVE_ID} */
    suspend fun getDirectiveWithResponse(
        DIRECTIVEID: String,
        options: RequestOptions
    ): Pair<DirectiveResponse, Response>

    /** DELETE /robots/v0/directives/{DIRECTIVE_ID} */
    suspend fun deleteDirective(
        DIRECTIVEID: String,
        options: RequestOptions
    )

    /** DELETE /robots/v0/directives/{DIRECTIVE_ID} */
    suspend fun deleteDirectiveWithResponse(
        DIRECTIVEID: String,
        options: RequestOptions
    ): Response

    /** GET /robots/v0/directives/{DIRECTIVE_ID}/runs */
    suspend fun listDirectiveRuns(
        DIRECTIVEID: String,
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ): DirectiveRunListResponse

    /** GET /robots/v0/directives/{DIRECTIVE_ID}/runs */
    suspend fun listDirectiveRunsWithResponse(
        DIRECTIVEID: String,
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ): Pair<DirectiveRunListResponse, Response>

    /** POST /robots/v0/directives/{DIRECTIVE_ID}/runs */
    suspend fun runDirective(
        DIRECTIVEID: String,
        body: RunDirectiveRequest,
        options: RequestOptions
    ): DirectiveRunResponse

    /** POST /robots/v0/directives/{DIRECTIVE_ID}/runs */
    suspend fun runDirectiveWithResponse(
        DIRECTIVEID: String,
        body: RunDirectiveRequest,
        options: RequestOptions
    ): Pair<DirectiveRunResponse, Response>

    /** GET /robots/v0/directives/{DIRECTIVE_ID}/runs/{RUN_ID} */
    suspend fun getDirectiveRun(
        DIRECTIVEID: String,
        RUNID: String,
        options: RequestOptions
    ): DirectiveRunDetailResponse

    /** GET /robots/v0/directives/{DIRECTIVE_ID}/runs/{RUN_ID} */
    suspend fun getDirectiveRunWithResponse(
        DIRECTIVEID: String,
        RUNID: String,
        options: RequestOptions
    ): Pair<DirectiveRunDetailResponse, Response>
}
