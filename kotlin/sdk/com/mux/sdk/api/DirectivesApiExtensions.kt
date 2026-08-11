package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /robots/v0/directives */
public suspend fun DirectivesApi.listDirectives(
    limit: Int?,
    page: Int?
): DirectiveListResponse {
    return this.listDirectives(limit = limit, page = page, options = RequestOptions())
}

/** GET /robots/v0/directives */
public suspend fun DirectivesApi.listDirectivesWithResponse(
    limit: Int?,
    page: Int?
): Pair<DirectiveListResponse, Response> {
    return this.listDirectivesWithResponse(limit = limit, page = page, options = RequestOptions())
}

/** POST /robots/v0/directives */
public suspend fun DirectivesApi.createDirective(
    body: CreateDirectiveRequest
): DirectiveResponse {
    return this.createDirective(body = body, options = RequestOptions())
}

/** POST /robots/v0/directives */
public suspend fun DirectivesApi.createDirectiveWithResponse(
    body: CreateDirectiveRequest
): Pair<DirectiveResponse, Response> {
    return this.createDirectiveWithResponse(body = body, options = RequestOptions())
}

/** GET /robots/v0/directives/{DIRECTIVE_ID} */
public suspend fun DirectivesApi.getDirective(
    DIRECTIVEID: String
): DirectiveResponse {
    return this.getDirective(DIRECTIVEID = DIRECTIVEID, options = RequestOptions())
}

/** GET /robots/v0/directives/{DIRECTIVE_ID} */
public suspend fun DirectivesApi.getDirectiveWithResponse(
    DIRECTIVEID: String
): Pair<DirectiveResponse, Response> {
    return this.getDirectiveWithResponse(DIRECTIVEID = DIRECTIVEID, options = RequestOptions())
}

/** DELETE /robots/v0/directives/{DIRECTIVE_ID} */
public suspend fun DirectivesApi.deleteDirective(
    DIRECTIVEID: String
) {
    this.deleteDirective(DIRECTIVEID = DIRECTIVEID, options = RequestOptions())
}

/** DELETE /robots/v0/directives/{DIRECTIVE_ID} */
public suspend fun DirectivesApi.deleteDirectiveWithResponse(
    DIRECTIVEID: String
): Response {
    return this.deleteDirectiveWithResponse(DIRECTIVEID = DIRECTIVEID, options = RequestOptions())
}

/** GET /robots/v0/directives/{DIRECTIVE_ID}/runs */
public suspend fun DirectivesApi.listDirectiveRuns(
    DIRECTIVEID: String,
    limit: Int?,
    page: Int?
): DirectiveRunListResponse {
    return this.listDirectiveRuns(DIRECTIVEID = DIRECTIVEID, limit = limit, page = page, options = RequestOptions())
}

/** GET /robots/v0/directives/{DIRECTIVE_ID}/runs */
public suspend fun DirectivesApi.listDirectiveRunsWithResponse(
    DIRECTIVEID: String,
    limit: Int?,
    page: Int?
): Pair<DirectiveRunListResponse, Response> {
    return this.listDirectiveRunsWithResponse(DIRECTIVEID = DIRECTIVEID, limit = limit, page = page, options = RequestOptions())
}

/** POST /robots/v0/directives/{DIRECTIVE_ID}/runs */
public suspend fun DirectivesApi.runDirective(
    DIRECTIVEID: String,
    body: RunDirectiveRequest
): DirectiveRunResponse {
    return this.runDirective(DIRECTIVEID = DIRECTIVEID, body = body, options = RequestOptions())
}

/** POST /robots/v0/directives/{DIRECTIVE_ID}/runs */
public suspend fun DirectivesApi.runDirectiveWithResponse(
    DIRECTIVEID: String,
    body: RunDirectiveRequest
): Pair<DirectiveRunResponse, Response> {
    return this.runDirectiveWithResponse(DIRECTIVEID = DIRECTIVEID, body = body, options = RequestOptions())
}

/** GET /robots/v0/directives/{DIRECTIVE_ID}/runs/{RUN_ID} */
public suspend fun DirectivesApi.getDirectiveRun(
    DIRECTIVEID: String,
    RUNID: String
): DirectiveRunDetailResponse {
    return this.getDirectiveRun(DIRECTIVEID = DIRECTIVEID, RUNID = RUNID, options = RequestOptions())
}

/** GET /robots/v0/directives/{DIRECTIVE_ID}/runs/{RUN_ID} */
public suspend fun DirectivesApi.getDirectiveRunWithResponse(
    DIRECTIVEID: String,
    RUNID: String
): Pair<DirectiveRunDetailResponse, Response> {
    return this.getDirectiveRunWithResponse(DIRECTIVEID = DIRECTIVEID, RUNID = RUNID, options = RequestOptions())
}
