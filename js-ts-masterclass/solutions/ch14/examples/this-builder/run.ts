class QueryBuilder {
  private fields: string[] = [];
  select(field: string): this {
    this.fields.push(field);
    return this;
  }
  build(): string {
    return this.fields.join(",");
  }
}
console.log(new QueryBuilder().select("id").select("status").build());
