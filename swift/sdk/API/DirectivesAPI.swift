import Foundation

public protocol DirectivesAPI {
    /// GET /robots/v0/directives
    func listDirectives(
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ) async throws -> DirectiveListResponse

    /// GET /robots/v0/directives
    func listDirectivesWithResponse(
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ) async throws -> (DirectiveListResponse, HTTPURLResponse)

    /// POST /robots/v0/directives
    func createDirective(
        body: CreateDirectiveRequest,
        options: RequestOptions
    ) async throws -> DirectiveResponse

    /// POST /robots/v0/directives
    func createDirectiveWithResponse(
        body: CreateDirectiveRequest,
        options: RequestOptions
    ) async throws -> (DirectiveResponse, HTTPURLResponse)

    /// GET /robots/v0/directives/{DIRECTIVE_ID}
    func getDirective(
        DIRECTIVEID: String,
        options: RequestOptions
    ) async throws -> DirectiveResponse

    /// GET /robots/v0/directives/{DIRECTIVE_ID}
    func getDirectiveWithResponse(
        DIRECTIVEID: String,
        options: RequestOptions
    ) async throws -> (DirectiveResponse, HTTPURLResponse)

    /// DELETE /robots/v0/directives/{DIRECTIVE_ID}
    func deleteDirective(
        DIRECTIVEID: String,
        options: RequestOptions
    ) async throws

    /// DELETE /robots/v0/directives/{DIRECTIVE_ID}
    func deleteDirectiveWithResponse(
        DIRECTIVEID: String,
        options: RequestOptions
    ) async throws -> HTTPURLResponse

    /// GET /robots/v0/directives/{DIRECTIVE_ID}/runs
    func listDirectiveRuns(
        DIRECTIVEID: String,
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ) async throws -> DirectiveRunListResponse

    /// GET /robots/v0/directives/{DIRECTIVE_ID}/runs
    func listDirectiveRunsWithResponse(
        DIRECTIVEID: String,
        limit: Int?,
        page: Int?,
        options: RequestOptions
    ) async throws -> (DirectiveRunListResponse, HTTPURLResponse)

    /// POST /robots/v0/directives/{DIRECTIVE_ID}/runs
    func runDirective(
        DIRECTIVEID: String,
        body: RunDirectiveRequest,
        options: RequestOptions
    ) async throws -> DirectiveRunResponse

    /// POST /robots/v0/directives/{DIRECTIVE_ID}/runs
    func runDirectiveWithResponse(
        DIRECTIVEID: String,
        body: RunDirectiveRequest,
        options: RequestOptions
    ) async throws -> (DirectiveRunResponse, HTTPURLResponse)

    /// GET /robots/v0/directives/{DIRECTIVE_ID}/runs/{RUN_ID}
    func getDirectiveRun(
        DIRECTIVEID: String,
        RUNID: String,
        options: RequestOptions
    ) async throws -> DirectiveRunDetailResponse

    /// GET /robots/v0/directives/{DIRECTIVE_ID}/runs/{RUN_ID}
    func getDirectiveRunWithResponse(
        DIRECTIVEID: String,
        RUNID: String,
        options: RequestOptions
    ) async throws -> (DirectiveRunDetailResponse, HTTPURLResponse)
}
