import { VersioningType } from "@nestjs/common";
import { DocumentBuilder, SwaggerModule } from "@nestjs/swagger";
export function configureHttpDocumentation(app) {
    app.enableVersioning({ type: VersioningType.URI });
    const config = new DocumentBuilder()
        .setTitle("Ledgerly API")
        .setDescription("Versioned ledger service contract")
        .setVersion("1.0")
        .build();
    const document = SwaggerModule.createDocument(app, config);
    SwaggerModule.setup("docs", app, document);
}
//# sourceMappingURL=http-documentation.js.map